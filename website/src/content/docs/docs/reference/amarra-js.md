---
title: amarra.js
description: The public HTML contract for Drive, frames, and the shipped amarra-hook builtins.
sidebar:
  order: 6
---

`amarra.js` is the one script a generated app ships (`/static/js/amarra.js`). It powers **Drive** (intercepting navigations and morphing the page) and the built-in `amarra-hook` behaviors. HTMX is not a public dependency.

## How Drive works

Drive intercepts **all same-origin clicks and submits by default** — there is no opt-in attribute. Plain `<a>`, `<form>`, `{{ linkTo }}`, and kit `<.form>` are all captured, turned into a `fetch` with an `Amarra-Drive: true` header plus CSRF, and the response morphs `#amarra-main`.

The first load, `curl`, and crawlers get the full layout. Opt an element out of Drive with `data-amarra-skip`.

Drive morphs only `#amarra-main`. To refresh a shell node (nav badge, counter), the response includes `<template data-amarra-outlet="id">…</template>` outside main; after the morph, Drive copies the template into `#id` with `replaceChildren` (no scripts). Helpers: `view.Outlet("id", inner)` / `{{ outlet "id" .N }}`. A response without the template leaves the node as-is. Missing ids are ignored.

A request that swaps the layout **shell** (login, signup, logout) must change the `data-amarra-shell` marker on `<body>` — the scaffold emits `auth`/`app` from `.Site.LoggedIn`. Drive compares it and does a full navigation instead of morphing `#amarra-main`, so the page does not stay inside the previous shell (#249).

The layout renders `<meta name="csrf-token">`, and Drive sends `X-CSRF-Token` on its requests (paired with the double-submit `cais_csrf` cookie).

After a morph, `applyHead` copies a closed set from the response `<head>` onto `document.head`: `link[rel=canonical]`, `link[rel=alternate][hreflang]`, `meta[name=description]`, `meta[property^="og:"]`, `meta[name^="twitter:"]`, and `script[type="application/ld+json"]` (JSON-LD via `textContent`). A tag present only on the previous page is removed. Stylesheets, preloads, and other scripts stay on the layout (#403).

## Scripts and morph reuse

A node with the same `id` in both responses is the same DOM node after a morph: JS listeners and expando properties survive, while `value`/attributes come from the new HTML and JS-only `data-*` attributes are removed. Inline `<script>` tags do not run on a morph; put behavior in a static layout script and either delegate on `document` once behind a `window` flag or tear down before re-init (`removeEventListener`, `disconnect`, `cloneNode`) on `amarra:morphed`.

Do not use `dataset.ready` as an initialization guard: the morph removes the `data-*` attribute, so the guard does not skip the re-init and `addEventListener` stacks a second listener. The built-in hooks follow `updated` → `disconnect` → `connect`.

## Attributes

| Attribute                       | Applies to               | Effect                                                                                |
| ------------------------------- | ------------------------ | ------------------------------------------------------------------------------------- |
| `data-amarra-skip`              | `<a>`, `<form>`          | Opt that element out of Drive; it navigates or submits normally.                      |
| `data-amarra-shell`             | `<body>`                 | Shell marker (`auth` / `app`); a different value in the response forces a full visit. |
| `data-amarra-confirm`           | click / submit source    | Ask for confirmation (text is the value) before running the request.                  |
| `data-amarra-method`            | link                     | Use this HTTP method for the link (for example `delete`).                             |
| `data-amarra-disable-with`      | submit / button          | Label the control switches to while its request is in flight.                         |
| `data-amarra-frame`             | link / form              | Target a named frame instead of the default `#amarra-main` morph.                     |
| `data-amarra-outlet`            | `<template>`             | After morphing `#amarra-main`, copy the template into `#id` in the shell (#397).      |
| `amarra-click`                  | element                  | Bind a click action.                                                                  |
| `amarra-change`                 | element                  | Bind a change action.                                                                 |
| `amarra-submit`                 | element                  | Bind a submit action.                                                                 |
| `amarra-debounce`               | element                  | Debounce the bound action.                                                            |
| `amarra-hook`                   | element                  | Attach a built-in hook by name (see below).                                           |
| `amarra-live`                   | element                  | Opt the element into the Live WebSocket hub.                                          |
| `<amarra-frame loading="lazy">` | `<amarra-frame>` element | Frame element; `loading="lazy"` defers it until needed.                               |

## Built-in hooks (`amarra-hook`)

Set `amarra-hook="<name>"` on a container to turn on a built-in behavior.

| Hook        | Markup it expects                                                                                                                                                                             | Behavior                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         |
| ----------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `bulk`      | container `amarra-hook="bulk"`, `input[data-amarra-bulk-all]`, row checkboxes `input[data-amarra-bulk-row]`, optional `[data-amarra-bulk-bar]` + `[data-amarra-bulk-count]`                   | Select-all on the current page. The header shows `indeterminate` when some rows are selected, and the optional bar appears when the count is greater than zero. The action itself stays a Drive POST/DELETE of the selected ids.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 |
| `clipboard` | `data-amarra-copy`                                                                                                                                                                            | Copy the given text to the clipboard.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            |
| `dialog`    | container `amarra-hook="dialog"`, `a\|button[data-amarra-dialog-open]`, `dialog[data-amarra-dialog-target]` with optional inner `<amarra-frame>`, optional `button[data-amarra-dialog-close]` | Native `<dialog>` via `showModal()` (Esc, focus trap, `::backdrop`). `aria-modal="true"` on connect; focus returns to the opener on close. An opener `href` or `data-amarra-dialog-src` is copied onto the inner `<amarra-frame>` (or `[data-amarra-dialog-body]`); setting `src` loads the fragment via `Amarra-Frame`. `preventDefault` runs first so Drive does not morph `#amarra-main`. Static dialogs without href stay as they are. `<.modal>` and `<.drawer>` render dialog targets. A server-rendered `<dialog open>` is promoted to `showModal()` on connect (a 422 re-render keeps the editor open). A morph that drops `open` releases the top layer (the 303 after a save), so clicks keep working. |
| `dropdown`  | container `amarra-hook="dropdown"`, `button[data-amarra-dropdown-button aria-expanded]`, `div[data-amarra-dropdown-menu hidden]`                                                              | Row actions / overflow menus. Click toggles; Esc and outside clicks close; a menu-item click closes after acting.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                |
| `nav`       | nav container `amarra-hook="nav"` with `data-amarra-nav-on` / `data-amarra-nav-off` class lists                                                                                               | Re-sync the active link after a Drive morph. Matches `a.pathname === location.pathname` (query ignored), sets `aria-current="page"`, and runs on connect, `amarra:morphed`, and `popstate`.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      |
| `password`  | control plus optional `data-amarra-password-for`                                                                                                                                              | Toggle `type` and `aria-pressed`. Falls back to the closest sibling `input` when `data-amarra-password-for` is missing; swaps `aria-label` via `data-amarra-label-show` / `data-amarra-label-hide`. Icons accept `data-amarra-password-icon` (`data-cais-password-icon` is a legacy alias).                                                                                                                                                                                                                                                                                                                                                                                                                      |
| `reveal`    | control with `data-amarra-reveal-show` and `data-amarra-reveal-target`                                                                                                                        | Show or hide the target when the control value matches — no Drive round-trip.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    |
| `select`    | `<select>` — the kit `<.select>` / `fieldSelect` emit `amarra-hook="select"`, and any bare `<select>` is auto-enhanced                                                                        | Search-by-default combobox: the native control stays in the DOM (value, `required`, iOS) but is clipped, and a trigger + filtered listbox is injected, writing the choice back and firing `change`. Coarse pointers keep the OS picker. Opt out with `data-amarra-select-search="false"`; the search placeholder comes from `data-amarra-select-search-placeholder` (defaults by `document.documentElement.lang`).                                                                                                                                                                                                                                                                                               |
| `sidebar`   | button `amarra-hook="sidebar"` with `data-amarra-sidebar-target="#amarra-nav"`                                                                                                                | Off-canvas rail toggle. Sets `data-amarra-sidebar-open` on the panel, keeps `aria-expanded` in sync, and closes on Esc or an outside click.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      |
| `theme`     | control with `amarra-hook="theme"`                                                                                                                                                            | Toggle `html.light`, persist `localStorage["amarra-theme"]`, and update the optional `theme-color` meta.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         |
| `tour`      | container `amarra-hook="tour"`, `[data-amarra-tour-start]`, N x `[data-amarra-tour-step]` with `data-amarra-tour-title` / `data-amarra-tour-text`                                             | Data-attribute walkthrough: darkens the page and spotlights each step in DOM order with a balloon (Anterior / Próximo → Concluir / pular / `n / total`). The app only supplies the copy; the hook owns the overlay, the scroll/resize reposition (rAF) and the keyboard (`→`/`Enter`, `←`, `Esc`). Invisible steps are skipped and focus returns to the start button.                                                                                                                                                                                                                                                                                                                                            |

CI compares this table to `register(...)` in `pkg/amarra/js/hook.mjs`. Add a row when you register a builtin; drop a row when you remove one.

### Hook examples

```html
<div amarra-hook="clipboard" data-amarra-copy="hi">Copy</div>

<button
  type="button"
  amarra-hook="password"
  data-amarra-password-for="#password"
  data-amarra-label-show="Show password"
  data-amarra-label-hide="Hide password"
>
  Show
</button>

<select
  amarra-hook="reveal"
  data-amarra-reveal-show="access_keys"
  data-amarra-reveal-target="#aws-keys"
>
  <option value="default_chain">Default chain</option>
  <option value="access_keys">Access keys</option>
</select>
<div id="aws-keys" hidden>…keys…</div>

<button
  type="button"
  amarra-hook="theme"
  data-amarra-theme-key="app-theme"
  data-amarra-theme-color="#f5f5f4"
  data-amarra-theme-color-off="#0f172a"
  data-amarra-theme-on-label="Dark mode"
  data-amarra-theme-off-label="Light mode"
>
  Light mode
</button>

<div amarra-hook="tour">
  <button type="button" data-amarra-tour-start>How it works</button>
  <section data-amarra-tour-step data-amarra-tour-title="Summary" data-amarra-tour-text="…">
    …
  </section>
  <section data-amarra-tour-step data-amarra-tour-title="Filters" data-amarra-tour-text="…">
    …
  </section>
</div>

<!-- Any <select> gets search by default; opt out or set the placeholder: -->
<.select name="distributor" label="Distributor">
  <option value="">Select…</option>
  <option value="cpfl">Grupo CPFL</option>
  <option value="enel">Enel</option>
</.select>
<select name="plain" data-amarra-select-search-placeholder="Filter states">…</select>
<select name="keep_native" data-amarra-select-search="false">…</select>
```

The `theme` hook is configurable per element:

| Attribute                                                    | Default        | Purpose                                      |
| ------------------------------------------------------------ | -------------- | -------------------------------------------- |
| `data-amarra-theme-key`                                      | `amarra-theme` | `localStorage` key.                          |
| `data-amarra-theme-class`                                    | `light`        | Class toggled on `html`.                     |
| `data-amarra-theme-color` / `data-amarra-theme-color-off`    | —              | Hex for the `theme-color` meta.              |
| `data-amarra-theme-on-label` / `data-amarra-theme-off-label` | —              | Swap the button text (keeps `aria-pressed`). |

A fresh scaffold ships this toggle in the sidebar and the palette in CSS variables — `input.css` declares `--amarra-ink` / `-foam` / `-copper` / `-tide` (`:root` dark, `html.light` light) and `tailwind.config.js` reads them as `rgb(var(--amarra-*) / <alpha-value>)`, so the class flip re-themes the kit instead of a few overrides.

## Theme FOUC snippet

Put this in the layout `<head>` before CSS so a stored light theme does not flash dark. If you set a custom `data-amarra-theme-key`, copy that key into the snippet so restore matches.

```html
<script nonce="{{ .CSPNonce }}">
  try {
    if (localStorage.getItem("amarra-theme") === "light")
      document.documentElement.classList.add("light");
  } catch (e) {}
</script>
```

:::note
The Content Security Policy `script-src` is `'self'` plus a per-request nonce (`view.Write` injects `.CSPNonce`). See the [security model](/amarra-cais/docs/explanation/security-model/).
:::

:::tip
`amarra-live` is opt-in and only needed for real-time pages; CRUD stays on Drive. See [Forms and validation](/amarra-cais/docs/how-to/forms-and-validation/) for the form side of the contract.
:::
