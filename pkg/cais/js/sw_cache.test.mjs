import test from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import vm from "node:vm";

const SW_SOURCE = readFileSync(new URL("../pwa/assets/sw.js", import.meta.url), "utf8");
const CACHE = "cais-static-v1";

function response(body, headers = {}) {
  return {
    ok: true,
    type: "basic",
    body,
    headers: { get: (name) => headers[String(name).toLowerCase()] ?? null },
    clone() {
      return response(body, headers);
    },
  };
}

function request(url, { method = "GET", mode = "cors", accept = "text/html" } = {}) {
  return {
    url,
    method,
    mode,
    headers: {
      get: (name) => (String(name).toLowerCase() === "accept" ? accept : null),
    },
  };
}

function createServiceWorker({ fetchImpl, putError } = {}) {
  const handlers = {};
  const stores = new Map();
  const cacheEntries = (name) => {
    if (!stores.has(name)) stores.set(name, new Map());
    return stores.get(name);
  };
  const cacheStore = cacheEntries(CACHE);
  const deleted = [];
  const fetchCalls = [];
  const sandbox = {
    self: {
      addEventListener(type, fn) {
        (handlers[type] ||= []).push(fn);
      },
      skipWaiting() {
        return Promise.resolve();
      },
      clients: {
        claim() {
          return Promise.resolve();
        },
      },
    },
    caches: {
      async open(name) {
        const entries = cacheEntries(name);
        return {
          async put(req, res) {
            if (putError) throw putError;
            entries.set(req.url, res);
          },
          async addAll(urls) {
            for (const url of urls)
              entries.set(new URL(url, "https://app.test").href, response(url));
          },
        };
      },
      keys() {
        return Promise.resolve([...stores.keys()]);
      },
      delete(name) {
        deleted.push(name);
        return Promise.resolve(stores.delete(name));
      },
      async match(req, { cacheName } = {}) {
        const key = typeof req === "string" ? new URL(req, "https://app.test").href : req.url;
        if (cacheName) return stores.get(cacheName)?.get(key);
        for (const entries of stores.values()) {
          if (entries.has(key)) return entries.get(key);
        }
      },
    },
    fetch: (req, init) => {
      fetchCalls.push({ req, init });
      return (fetchImpl ?? (() => Promise.resolve(response("ok"))))(req, init);
    },
    Response: { error: () => ({ type: "error" }) },
    URL,
    console: { error() {} },
  };
  vm.createContext(sandbox);
  vm.runInContext(SW_SOURCE, sandbox);
  return { handlers, cacheStore, deleted, fetchCalls, self: sandbox.self };
}

async function fireLifecycle(handlers, type, fields = {}) {
  const pending = [];
  for (const fn of handlers[type] || []) {
    fn({ ...fields, waitUntil: (promise) => pending.push(promise) });
  }
  await Promise.all(pending);
}

async function fire(handlers, req) {
  let responded;
  for (const fn of handlers.fetch || []) {
    fn({
      request: req,
      respondWith(promise) {
        responded = promise;
      },
    });
  }
  const res = await responded;
  await new Promise((resolve) => setTimeout(resolve, 0));
  return res;
}

// #114: view.Write sends Cache-Control: no-store on authenticated pages and
// Drive fragments are per-user; the SW cached any ok response and served it in
// the offline fallback — leaking the previous user's dashboard on shared devices.
test("service worker never caches no-store responses", async () => {
  const { handlers, cacheStore } = createServiceWorker({
    fetchImpl: () => Promise.resolve(response("dashboard", { "cache-control": "no-store" })),
  });
  const res = await fire(handlers, request("https://app.test/dashboard", { mode: "navigate" }));
  assert.equal(res.body, "dashboard");
  assert.equal(cacheStore.size, 0, "no-store HTML must not enter the Cache Storage");
});

test("service worker never caches private responses", async () => {
  const { handlers, cacheStore } = createServiceWorker({
    fetchImpl: () =>
      Promise.resolve(response("dashboard", { "cache-control": "private, max-age=0" })),
  });
  await fire(handlers, request("https://app.test/dashboard", { mode: "navigate" }));
  assert.equal(cacheStore.size, 0, "private HTML must not enter the Cache Storage");
});

test("service worker still caches cacheable static assets", async () => {
  const { handlers, cacheStore } = createServiceWorker({
    fetchImpl: () => Promise.resolve(response("js", { "cache-control": "max-age=3600" })),
  });
  const res = await fire(
    handlers,
    request("https://app.test/static/js/amarra.js", { accept: "*/*" })
  );
  assert.equal(res.body, "js");
  assert.equal(cacheStore.get("https://app.test/static/js/amarra.js").body, "js");
});

test("navigation fallback serves offline.html instead of a cached page", async () => {
  const { handlers, cacheStore } = createServiceWorker({
    fetchImpl: () => Promise.reject(new Error("offline")),
  });
  await fireLifecycle(handlers, "install");
  cacheStore.set("https://app.test/dashboard", response("previous-user-dashboard"));

  const res = await fire(handlers, request("https://app.test/dashboard", { mode: "navigate" }));
  assert.equal(res.body, "/static/offline.html");
});

test("Drive fragment failure never serves a cached page", async () => {
  const { handlers, cacheStore } = createServiceWorker({
    fetchImpl: () => Promise.reject(new Error("offline")),
  });
  cacheStore.set("https://app.test/dashboard", response("previous-user-dashboard"));

  const res = await fire(handlers, request("https://app.test/dashboard"));
  assert.equal(res.type, "error");
});

for (const trigger of ["POST /logout", "amarra:clear-cache"]) {
  test(`${trigger} clears runtime entries and preserves the offline page`, async () => {
    const { handlers, cacheStore, deleted } = createServiceWorker({
      fetchImpl: async (req) => {
        if (req.method === "POST") return response("", { location: "/login" });
        throw new Error("offline");
      },
    });
    await fireLifecycle(handlers, "install");
    await fireLifecycle(handlers, "activate");
    cacheStore.set("https://app.test/dashboard", response("previous page"));

    if (trigger === "POST /logout") {
      const res = await fire(handlers, request("https://app.test/logout", { method: "POST" }));
      assert.equal(res.ok, true);
    } else {
      await fireLifecycle(handlers, "message", { data: { type: trigger } });
    }
    assert.deepEqual(deleted, [CACHE]);
    const navigation = await fire(handlers, request("https://app.test/", { mode: "navigate" }));
    assert.equal(navigation.body, "/static/offline.html");
  });
}

for (const path of ["/static/css/styles.css", "/static/img/hero.jpg"]) {
  test(`service worker returns ${path} when Cache.put fails`, async () => {
    const { handlers } = createServiceWorker({ putError: new Error("QuotaExceededError") });
    const res = await fire(handlers, request(`https://app.test${path}`));
    assert.equal(res.body, "ok");
  });
}

// #359: network-first for amarra.js/css used a bare fetch(), so the browser
// HTTP cache could still return last year's bytes even after a deploy.
test("network-first CSS and JS revalidate the HTTP cache", async () => {
  const { handlers, fetchCalls } = createServiceWorker({
    fetchImpl: () => Promise.resolve(response("fresh", { "cache-control": "max-age=31536000" })),
  });
  await fire(handlers, request("https://app.test/static/js/amarra.js", { accept: "*/*" }));
  await fire(handlers, request("https://app.test/static/css/styles.css", { accept: "text/css" }));
  assert.equal(fetchCalls.length, 2);
  for (const call of fetchCalls) {
    assert.equal(call.init?.cache, "no-cache");
  }
});

// #399: app JS used to be cache-first under the /static/ catch-all.
test("network-first covers app JS under /static/js/", async () => {
  const sw = createServiceWorker({
    fetchImpl: () => Promise.resolve(response("fresh-app-js", { "cache-control": "max-age=3600" })),
  });
  sw.cacheStore.set("https://app.test/static/js/sintaxe.js", response("stale-app-js"));
  const res = await fire(
    sw.handlers,
    request("https://app.test/static/js/sintaxe.js", { accept: "*/*" })
  );
  assert.equal(res.body, "fresh-app-js");
  assert.equal(sw.fetchCalls.length, 1);
  assert.equal(sw.fetchCalls[0].init?.cache, "no-cache");
});

test("network-first app JS still falls back to Cache Storage when offline", async () => {
  const sw = createServiceWorker({
    fetchImpl: () => Promise.reject(new Error("offline")),
  });
  sw.cacheStore.set("https://app.test/static/js/sintaxe.js", response("cached-js"));
  const res = await fire(
    sw.handlers,
    request("https://app.test/static/js/sintaxe.js", { accept: "*/*" })
  );
  assert.equal(res.body, "cached-js");
});

test("icons, images, and manifest stay cache-first", async () => {
  const sw = createServiceWorker({
    fetchImpl: () => Promise.resolve(response("fresh", { "cache-control": "max-age=3600" })),
  });
  sw.cacheStore.set("https://app.test/static/icons/icon-192.png", response("cached-icon"));
  sw.cacheStore.set("https://app.test/static/manifest.webmanifest", response("cached-manifest"));
  sw.cacheStore.set("https://app.test/static/img/hero.jpg", response("cached-img"));

  const icon = await fire(
    sw.handlers,
    request("https://app.test/static/icons/icon-192.png", { accept: "image/png" })
  );
  const manifest = await fire(
    sw.handlers,
    request("https://app.test/static/manifest.webmanifest", { accept: "application/manifest+json" })
  );
  const img = await fire(
    sw.handlers,
    request("https://app.test/static/img/hero.jpg", { accept: "image/jpeg" })
  );
  assert.equal(icon.body, "cached-icon");
  assert.equal(manifest.body, "cached-manifest");
  assert.equal(img.body, "cached-img");
  assert.equal(sw.fetchCalls.length, 0, "cache-first must not hit the network when cached");
});

test("network-first CSS still falls back to Cache Storage when offline", async () => {
  const { handlers, cacheStore } = createServiceWorker({
    fetchImpl: () => Promise.reject(new Error("offline")),
  });
  cacheStore.set("https://app.test/static/css/styles.css", response("cached-css"));
  const res = await fire(
    handlers,
    request("https://app.test/static/css/styles.css", { accept: "text/css" })
  );
  assert.equal(res.body, "cached-css");
});

// #421: web/sw.custom.js rules reach the SW through self.amarraSwFetchBefore.
// Returning true lets the browser handle the request (no respondWith at all).
test("custom fetch hook can bypass framework navigation handling", async () => {
  const seen = [];
  const sw = createServiceWorker({
    fetchImpl: () => Promise.resolve(response("html")),
  });
  sw.self.amarraSwFetchBefore = (event, request, url) => {
    seen.push({ method: request.method, path: url.pathname });
    return /^\/projetos\/\d+\/(pdf|xlsx|docx|dwg|dxf|svg)\//.test(url.pathname);
  };
  const res = await fire(
    sw.handlers,
    request("https://app.test/projetos/12/pdf/unifilar.pdf", { mode: "navigate" })
  );
  assert.equal(res, undefined, "bypassed request must not call event.respondWith");
  assert.equal(sw.fetchCalls.length, 0, "framework handlers must not fetch a bypassed URL");
  assert.deepEqual(seen, [{ method: "GET", path: "/projetos/12/pdf/unifilar.pdf" }]);
});

test("custom fetch hook can answer a request itself", async () => {
  const sw = createServiceWorker({
    fetchImpl: () => Promise.reject(new Error("network must not run")),
  });
  sw.self.amarraSwFetchBefore = (event, request, url) => {
    if (url.pathname !== "/api/custom") return false;
    event.respondWith(Promise.resolve(response("custom-response")));
    return true;
  };
  const res = await fire(sw.handlers, request("https://app.test/api/custom", { mode: "cors" }));
  assert.equal(res.body, "custom-response");
  assert.equal(sw.fetchCalls.length, 0);
});

test("non-matching requests continue through framework fetch handling", async () => {
  const sw = createServiceWorker({
    fetchImpl: () => Promise.resolve(response("dashboard")),
  });
  sw.self.amarraSwFetchBefore = () => false;
  const res = await fire(sw.handlers, request("https://app.test/dashboard", { mode: "navigate" }));
  assert.equal(res.body, "dashboard");
});

test("a throwing custom fetch hook does not break framework handling", async () => {
  const sw = createServiceWorker({
    fetchImpl: () => Promise.resolve(response("dashboard")),
  });
  sw.self.amarraSwFetchBefore = () => {
    throw new Error("boom");
  };
  const res = await fire(sw.handlers, request("https://app.test/dashboard", { mode: "navigate" }));
  assert.equal(res.body, "dashboard");
});
