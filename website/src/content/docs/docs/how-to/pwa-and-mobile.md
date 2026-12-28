---
title: PWA and mobile
description: Test on your phone over the LAN, bump the service worker cache, and pass the mobile doctor checklist.
sidebar:
  order: 9
---

Amarra apps ship as installable PWAs: manifest, service worker, offline page, icons, and fullscreen. A few commands keep that experience fresh while you develop on a phone.

## Test on your phone over the LAN

`boot.Print` shows the **LAN** URLs the server is reachable on for phone testing over Wi‑Fi. When the banner has scrolled away, `GET /health` returns the same list as `lan_urls` via `netutil.HealthPayload`:

```bash
curl -s http://localhost:8080/health
```

Use the `lan_urls` array — never concatenate `APP_URL` and the port by hand. In production `lan_urls` is omitted, since the app is only reachable on its public host.

## Bump the service worker cache

The service worker caches your CSS, JS, and pages. After you change templates or HTML, bump its cache so phones pick up the new assets:

```bash
amarra-cais pwa --bump
```

That refreshes the vendored assets and increments `CACHE_VERSION` in `sw.js`. `amarra-cais dev` auto-bumps the cache whenever `sw.js` exists, so local iteration stays fresh without a manual step. The service worker is network-first for `/static/js/` (framework and app JS) and `/static/css/`, and those fetches use `cache: "no-cache"` so a deploy is not stuck behind a year-old HTTP cache. Icons, images, and the web manifest stay cache-first and still need `--bump`.

## Custom service worker rules

`web/static/js/sw.js` is generated: every `amarra-cais pwa` (and every framework upgrade that asks for it) rewrites the file from the embedded template, so do not edit `sw.js` directly. Keep app-specific rules in `web/sw.custom.js` — `amarra-cais pwa` injects that file into the generated worker and never overwrites the source file.

The injected code runs once when the worker boots, after the framework helpers, so it can add constants, precache entries, or extra listeners. To intercept fetches **before** the built-in handlers (and before the `navigate` offline fallback), define `self.amarraSwFetchBefore(event, request, url)`. Return `true` to bypass the framework handling — it only calls `event.respondWith()` when the hook returns anything other than `true`:

```js
// web/sw.custom.js
self.amarraSwFetchBefore = (event, request, url) => {
  // Let the browser download these documents directly; the navigate handler
  // would intercept them and Chrome would save the file with the wrong name.
  if (/^\/projetos\/\d+\/(pdf|xlsx|docx|dwg|dxf|svg)\//.test(url.pathname)) {
    return true;
  }
  return false; // continue with the built-in network-first/cache-first rules
};
```

Returning `true` without calling `event.respondWith()` hands the request to the browser untouched. Call `event.respondWith(...)` inside the hook and return `true` to answer it yourself. If the hook throws, the error is logged and the built-in handlers still run. Re-run `amarra-cais pwa` after editing `web/sw.custom.js` so the change lands in `sw.js` (add `--bump` when phones should also drop their caches).

## Run the mobile checks

```bash
amarra-cais doctor --mobile
```

The mobile doctor verifies flash markup, Google Fonts CSP, `amarra.js`, the service-worker cache (network-first `/static/js/`), chat form CSS, the `#chat-messages` scroll container, and the health `lan_urls`.

:::caution
The default CSP blocks `fonts.googleapis.com`. A scaffold links the docs-site heading font (Fraunces) and already allows both font hosts in its generated `.env` — delete that `<link>` and the `CSP_STYLE_SRC` / `CSP_FONT_SRC` lines to get the strict-CSP, system-font default back.
:::

## Brand assets

Scaffolds ship the docs boat mark as `web/static/favicon.svg` (the tab icon), a **neutral placeholder** tile (`pkg/cais/pwa/assets/icon.png`, 512×512) plus a generated `icons/icon-512-maskable.png`, and the welcome `web/static/img/go-on-cais.jpg` used by the `cais_logo` define. The manifest splits `any` icons (192 + 512) from the `maskable` one. `amarra-cais doctor` warns while `web/static/favicon.svg`, `web/static/icons/*`, `og.png` and `img/go-on-cais.jpg` are still the shipped defaults. Replace them with your own brand before you ship; `amarra-cais pwa --force` resets brand assets back to the defaults if you need a clean slate. `new` writes the welcome JPG once — `amarra-cais pwa` refreshes runtime assets only and does not recreate it if your app deletes it (#382).

## Mobile checklist

1. `amarra-cais doctor --mobile`
2. `amarra-cais pwa --bump`
3. Open the boot **LAN** URL on your phone.
4. Stay on the page while an SSE stream runs — Drive morphs `#amarra-main`, and a full navigation drops the `EventSource`.

:::tip
If the phone shows a stale page, force-close the installed PWA so the service worker re-fetches assets after the cache bump.
:::

## Related

- [Streaming chat](/amarra-cais/docs/how-to/streaming-chat/) — why a live page must not navigate mid-stream.
- [Deploy to production](/amarra-cais/docs/how-to/deploy/) — ship the PWA assets beside the binary.
- [CLI reference](/amarra-cais/docs/reference/cli/) — `pwa`, `doctor`, and `dev`.
- [Your first app](/amarra-cais/docs/getting-started/your-first-app/) — the scaffold that ships this PWA setup.
