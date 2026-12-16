import test from "node:test";
import assert from "node:assert/strict";
import { frameHeaders, loadFrame, define, visitIntoFrame, observeLazy } from "./frame.mjs";

test("frameHeaders sets Amarra-Frame and CSRF", () => {
  const h = frameHeaders("cart", "tok");
  assert.equal(h["Amarra-Frame"], "cart");
  assert.equal(h["X-CSRF-Token"], "tok");
  assert.equal(h["Accept"], "text/html");
});

test("loadFrame fetches with Amarra-Frame and morphs", async () => {
  let req;
  const el = {
    id: "cart",
    innerHTML: "",
    getAttribute(name) {
      if (name === "src") return "/cart";
      if (name === "id") return "cart";
      return null;
    },
  };
  const fetchFn = async (url, opts) => {
    req = { url, opts };
    return { status: 200, text: async () => "<p>cart</p>" };
  };
  let morphed;
  await loadFrame(el, {
    fetchFn,
    morphFn: (node, html) => {
      morphed = { node, html };
    },
    csrfToken: "tok",
  });
  assert.equal(req.url, "/cart");
  assert.equal(req.opts.headers["Amarra-Frame"], "cart");
  assert.equal(req.opts.headers["X-CSRF-Token"], "tok");
  assert.equal(morphed.node, el);
  assert.equal(morphed.html, "<p>cart</p>");
});

test("loadFrame dispatches amarra:morphed", async () => {
  const events = [];
  const el = {
    getAttribute(name) {
      if (name === "src") return "/x";
      if (name === "id") return "f";
      return null;
    },
  };
  const doc = {
    dispatchEvent(ev) {
      events.push(ev.type);
      return true;
    },
  };
  await loadFrame(el, {
    document: doc,
    fetchFn: async () => ({ status: 200, text: async () => "<p>x</p>" }),
    morphFn() {},
  });
  assert.equal(events.includes("amarra:morphed"), true);
});

test("define returns false without customElements", () => {
  assert.equal(define({ customElements: null, HTMLElement: null }), false);
});

function registeredFrame({ loading } = {}) {
  let Frame;
  let observer;
  const requests = [];
  const attributes = new Map([
    ["src", "/first"],
    ["loading", loading],
  ]);
  define({
    customElements: {
      define(_name, klass) {
        Frame = klass;
      },
    },
    HTMLElement: class {
      getAttribute(name) {
        return attributes.get(name);
      }
    },
    IntersectionObserver: class {
      constructor(callback) {
        this.intersect = () => callback([{ isIntersecting: true }]);
        observer = this;
      }
      observe() {}
      disconnect() {}
    },
    fetchFn: async (url) => {
      requests.push(url);
      return { text: async () => "" };
    },
    morphFn() {},
  });

  const el = new Frame();
  const changeSrc = (next) => {
    const prev = attributes.get("src");
    attributes.set("src", next);
    el.attributeChangedCallback("src", prev, next);
  };
  return { el, requests, changeSrc, intersect: () => observer.intersect() };
}

test("an eager frame fetches once when the initial src precedes connectedCallback", () => {
  const { el, requests, changeSrc } = registeredFrame();
  el.attributeChangedCallback("src", null, "/first");
  el.connectedCallback();
  assert.deepEqual(requests, ["/first"]);
  changeSrc("/second");
  assert.deepEqual(requests, ["/first", "/second"]);
});

test("a lazy frame waits for intersection and loads the latest src", () => {
  const { el, requests, changeSrc, intersect } = registeredFrame({ loading: "lazy" });
  el.attributeChangedCallback("src", null, "/first");
  el.connectedCallback();
  changeSrc("/second");
  assert.deepEqual(requests, []);
  intersect();
  assert.deepEqual(requests, ["/second"]);
  changeSrc("/third");
  assert.deepEqual(requests, ["/second", "/third"]);
});

test("visitIntoFrame morphs the named frame instead of Drive", async () => {
  let req;
  const frameEl = {
    id: "cart",
    getAttribute(name) {
      if (name === "id") return "cart";
      if (name === "src") return this._src;
      return null;
    },
    setAttribute(name, value) {
      if (name === "src") this._src = value;
    },
  };
  const doc = {
    getElementById(id) {
      return id === "cart" ? frameEl : null;
    },
  };
  const fetchFn = async (url, opts) => {
    req = { url, opts };
    return { status: 200, text: async () => "<p>cart</p>" };
  };
  let morphed;
  const a = {
    getAttribute(name) {
      return name === "data-amarra-frame" ? "cart" : null;
    },
  };
  const ok = await visitIntoFrame(a, "/cart", {
    document: doc,
    fetchFn,
    morphFn: (node, html) => {
      morphed = { node, html };
    },
    csrfToken: "tok",
  });
  assert.equal(ok, true);
  assert.equal(req.url, "/cart");
  assert.equal(req.opts.headers["Amarra-Frame"], "cart");
  assert.equal(morphed.node, frameEl);
  assert.equal(morphed.html, "<p>cart</p>");
});

test("visitIntoFrame returns false for _top or missing frame", async () => {
  assert.equal(
    await visitIntoFrame(
      {
        getAttribute() {
          return "_top";
        },
      },
      "/x",
      { document: { getElementById: () => null } }
    ),
    false
  );
  assert.equal(
    await visitIntoFrame(
      {
        getAttribute() {
          return "missing";
        },
      },
      "/x",
      { document: { getElementById: () => null } }
    ),
    false
  );
});

test("observeLazy waits for intersection before fetching", async () => {
  let observed;
  let fetchCount = 0;
  const el = {
    getAttribute(name) {
      if (name === "src") return "/lazy";
      if (name === "id") return "panel";
      return null;
    },
  };
  const IO = class {
    constructor(cb) {
      this.cb = cb;
    }
    observe(node) {
      observed = node;
    }
    disconnect() {
      this.disconnected = true;
    }
  };
  observeLazy(el, {
    IntersectionObserver: IO,
    fetchFn: async () => {
      fetchCount += 1;
      return { status: 200, text: async () => "<p>x</p>" };
    },
    morphFn() {},
  });
  assert.equal(observed, el);
  assert.equal(fetchCount, 0);
});

// #125: the same frame could load twice; the older response could morph over
// the newer one or over a frame already replaced by a Drive morph.
test("loadFrame drops a superseded response", async () => {
  const morphed = [];
  const el = {
    isConnected: true,
    getAttribute: (name) => (name === "src" ? "/frame" : null),
    hasAttribute: () => false,
  };
  let resolveA;
  let resolveB;
  let call = 0;
  const fetchFn = () =>
    new Promise((resolve) => {
      call += 1;
      const html = call === 1 ? "<p>first</p>" : "<p>second</p>";
      const done = () => resolve({ text: async () => html });
      if (call === 1) resolveA = done;
      else resolveB = done;
    });

  const first = loadFrame(el, {
    fetchFn,
    document: null,
    morphFn: (_el, html) => morphed.push(html),
  });
  const second = loadFrame(el, {
    fetchFn,
    document: null,
    morphFn: (_el, html) => morphed.push(html),
  });
  resolveB();
  await second;
  resolveA();
  await first;

  assert.equal(morphed.length, 1);
  assert.equal(morphed[0], "<p>second</p>");
});

test("loadFrame skips a frame replaced by a morph", async () => {
  const morphed = [];
  const el = {
    isConnected: true,
    getAttribute: (name) => (name === "src" ? "/frame" : null),
    hasAttribute: () => false,
  };
  const fetchFn = async () => {
    el.isConnected = false; // Drive morph replaced the frame mid-flight
    return { text: async () => "<p>late</p>" };
  };
  await loadFrame(el, { fetchFn, document: null, morphFn: (_el, html) => morphed.push(html) });
  assert.equal(morphed.length, 0);
});
