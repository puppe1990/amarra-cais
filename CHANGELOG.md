# Changelog

All notable changes to the Cais framework are documented here.

Format based on [Keep a Changelog](https://keepachangelog.com/). Versioning follows [Semantic Versioning](https://semver.org/).

## [Unreleased]

## [0.29.5] - 2026-12-28

### Fixed

- `amarra-cais pwa` no longer discards app-specific service worker rules: keep them in `web/sw.custom.js` (injected at the `// amarra:sw-custom` marker) and define `self.amarraSwFetchBefore(event, request, url)` returning `true` to bypass the framework fetch handlers (#421).

### Upgrade

- Patch release: no API change. Run `amarra-cais upgrade v0.29.5` and `amarra-cais pwa` to refresh vendored `sw.js`. Move rules that were edited directly into `sw.js` to `web/sw.custom.js` (see the PWA guide); `--bump` is still required after icon, image, or manifest changes.

## [0.29.4] - 2026-12-17

### Fixed

- Scaffold and `g ci` pre-commit run the app's npm Prettier (`npx --no-install`, `language: system`) instead of `pre-commit/mirrors-prettier` v4 alpha, which pulled nodeenv Node 27 (#413).
- Searchable select: the native `<select>` is nested inside `.cais-select-search`, and the clip class lives in `@layer utilities` with `width/height: 1px !important` and `clip-path: inset(50%)`, so `.amarra-field` `w-full` cannot stretch `scrollWidth` (#414).

### Upgrade

- Patch release: no API change. Run `amarra-cais upgrade v0.29.4`.
- Run `amarra-cais pwa` so vendored `amarra.js` nests the native select. Copy the `.cais-select-search-native` utilities-layer clip from a fresh scaffold's `input.css` and rebuild CSS.

## [0.29.3] - 2026-12-16

### Fixed

- Workers recover jobs whose heartbeat expires after startup, keep their heartbeat while draining, and prevent a stale attempt from overwriting a new claim (#415).
- `g resource` detects collisions before it writes templates, models, or migrations (#416).
- The service worker returns successful network responses when cache writes fail, and logout preserves the public offline precache (#417).
- Eager frames fetch once on connect. Lazy frames wait until they enter the viewport, then subsequent `src` changes fetch normally (#418).

### Upgrade

- Run `amarra-cais upgrade v0.29.3`. The worker and jobs dashboard add the claim version column automatically when opening existing databases.
- Run `amarra-cais pwa` to refresh the vendored `amarra.js` and `sw.js`.

## [0.29.2] - 2026-12-13

### Fixed

- Dialog hook: a server-rendered `<dialog open>` (422 re-render, first paint) is promoted to `showModal()` on connect and again after a Drive morph, so it gets `::backdrop`, the focus trap and Esc. The `open` attribute is removed first because `showModal()` throws `InvalidStateError` while it is present (#410).
- Dialog hook: a morph that drops `open` from a shown dialog (the 303 after a save) releases the top layer with `showModal()` + `close()`. Chromium kept `:modal` with `.open` false and the invisible `::backdrop` swallowed every click — the page looked frozen after saving (#411).
- Kit `<.modal>` / `<.drawer>` accept the boolean `open` and emit the attribute; a tag without it inside `{{ range }}` no longer resolves `.Open` on the row struct (#410).

### Upgrade

- Patch release: no API change. Run `amarra-cais upgrade v0.29.2`.
- Run `amarra-cais pwa` so vendored `amarra.js` carries the dialog top-layer sync. `--bump` is still required after changing icons/images/manifest.
- Apps that worked around the ghost with a local `amarra:morphed` script can drop it.

## [0.29.1] - 2026-11-11

### Changed

- Drive, Live and theme `start` extract nested listeners so cyclomatic complexity is no longer charged to the outer function (#409).
- `amarra-cais g` dispatches through a `generateCmds` map; `--dry-run`/`--force` share `stripFlag` with destroy (#409).
- PWA `WriteStaticInertia`/`WriteStaticAmarra` share one `WriteStatic`; CLI name/field helpers share `joinCased`, `numberField`, `scanBoolLines`, `fieldNeedsGoType` and `displayFieldForList` (#409).
- `make crap` / `make dry` pin `--source-root`; `.metrics/` is gitignored (#409).

### Upgrade

- Patch release: no public API change. Run `amarra-cais upgrade v0.29.1`.
- Run `amarra-cais pwa` so vendored `amarra.js` matches the extracted Drive/Live/theme start. `--bump` is still required after changing icons/images/manifest.

## [0.29.0] - 2026-11-10

### Added

- Drive `applyHead` copies canonical, hreflang, description, og:/twitter: and JSON-LD (`application/ld+json` via `textContent`) from the response into `document.head`. Stylesheets and other scripts stay on the layout (#403).
- `amarra-cais destroy` reverses `g live`, `g stream chat` and `g job` through `.cais-generated.json` (#404).

### Fixed

- Void self-closing tags (`<meta … />`, `<link … />`) no longer feed `/` to `setAttribute`. Chromium threw `InvalidCharacterError` and Drive `visit` swallowed it, so morph and `pushState` never ran (#403).
- Unknown-generator errors list the real generators instead of a phantom `app` target (#404).
- Website-only PRs run `TestDocs_*` in `docs-site.yml`; `ci.yml` still ignores `website/**` (#407).

### Changed

- The committed `amarra.js` IIFE is minified. The version banner stays on line 1 so doctor can still match go.mod; `amarra-cais pwa` without `--bump` is enough because the SW already network-firsts `/static/js/` (#405).
- Drive JS is split: `drive.mjs` is a barrel over visit, html extract, outlets, and response. The 500-line godfile cap now covers `pkg/amarra/js/*.mjs` and skips `.worktrees` (#406).

### Upgrade

- Minor release: `destroy live|stream|job` is new public CLI, and Drive `applyHead` now copies SEO/social/JSON-LD tags. Run `amarra-cais upgrade v0.29.0`.
- Run `amarra-cais pwa` so vendored `amarra.js` is the minified IIFE and copies those head tags (void self-closing `/` is ignored). `--bump` is still required after changing icons/images/manifest.

## [0.28.0] - 2026-11-03

### Added

- Drive outlets: after morphing `#amarra-main`, `<template data-amarra-outlet="id">` copies into `#id` in the shell (`replaceChildren`, no scripts). Helper `view.Outlet("id", inner)` / `{{ outlet "id" .N }}`. A missing template or id is a no-op. The scaffold dashboard opts in with a tap counter 303 demo (#397).
- `{{ linkTo }}` accepts `skip: true` and emits `data-amarra-skip` so Drive leaves the click to the browser (#398).
- Dialog hook: an opener `href` or `data-amarra-dialog-src` is copied onto the inner `<amarra-frame>` (or `[data-amarra-dialog-body]`); setting `src` loads the fragment via `Amarra-Frame`. `preventDefault` runs first so Drive does not morph `#amarra-main`. Static dialogs without href stay as they are (#392).
- Kit `<.locale-toggle links="pt:/artigo/x,en:/en/y">` emits `<a hreflang data-amarra-skip>` for path-prefix i18n. POST `/locale` stays the default. `i18n.PathLocale(r, "en")` matches `/en` and `/en/...` so an app can inject `?lang=` before `LocaleMiddleware` (#400).

### Fixed

- Scaffold vendors `web/static/css/kit-classes.txt` so Tailwind still emits kit utilities when `go list -m` cannot see the module (PaaS CSS before `go: downloading`). `shippedKitContent()` warns instead of returning empty. Pins include `bg-copper` (#391).
- `scripts/smoke-production.sh` hides `go` from PATH, builds CSS against `kit-classes.txt`, and fails if `.bg-copper` or `.amarra-btn` is missing (#396).
- Service worker network-first fetch covers all of `/static/js/` (framework + app JS) and `/static/css/`, so a deploy of app JS no longer needs `amarra-cais pwa --bump`. Icons, images, and the web manifest stay cache-first (#399).
- `destroy handler dashboard` removes `POST /dashboard/tap`; `destroy auth` unwraps every `RequireAuthFunc("/login", dashboard.*)` (#397).

### Changed

- Production session cookie is `__Host-cais_session` (Secure, Path=/, no Domain), mirroring CSRF (#173). `TokenFromRequest` still reads a leftover `cais_session` so a deploy rotates without logging everyone out. `ClearCookie(Secure)` drops both names (#395).

### Upgrade

- Minor release: new public APIs (`view.Outlet`, `LinkTo` skip, `i18n.PathLocale`, locale-toggle `links`, `__Host-cais_session`). Run `amarra-cais upgrade v0.28.0`.
- Copy `web/static/css/kit-classes.txt` from a fresh scaffold (and keep it in `tailwind.config.js` `content`) if PaaS builds CSS before `go mod download`.
- Production logins issue `__Host-cais_session`. Leftover `cais_session` cookies still authenticate until they expire or the user signs out.
- Run `amarra-cais pwa` so vendored `amarra.js` and `sw.js` pick up outlets, dialog src, and network-first `/static/js/`. `--bump` is still required after changing icons/images/manifest.

## [0.27.0] - 2026-11-03

### Changed

- Default front redesigned, end to end: the scaffold layout, home, dashboard, auth pages (login/signup/reset/settings), the shipped kit, the generated resource pages, `pkg/cais/forms` helpers and `offline.html` share one craft direction — 4px rhythm, tinted neutral surfaces with a single accent, 16px/1.5 icons, sentence-case labels, roman Fraunces, radius scale 8/12/16, one easing curve and one entrance. Palette (ink/foam/copper/tide) and both themes keep working (#393).
- Home states what the app is: `%s is running` plus the real tagline, with the CLI command in the "Next steps" panel. The CTA opens the dashboard (`home.cta_open`) instead of doubling the header's "Sign in", and carries an arrow icon.
- Kit components render shared control classes (`.amarra-btn*`, `.amarra-field`, `.amarra-label`, `.amarra-error`) defined in the scaffold `input.css`. `<.flash />` draws on the palette (it was a slate box on dark), errors and toasts stop hardcoding reds, and the new `danger`/`success` CSS variables carry semantic colour in both themes.
- `pkg/cais/forms` helpers (`fieldInput`, `fieldSelect`, `fieldPassword`) render the same classes as the kit, so generator forms and kit forms look alike.
- Admin index clamps long URL cells (row actions clipped past the frame), resource pages drop the uppercase mono labels, and public list rows, pagination, empty states and the bulk bar follow the new rows/cards.

### Upgrade

- Minor release: the framework kit changes shape. Run `amarra-cais upgrade v0.27.0`.
- Copy the `@layer components` control block (`.amarra-btn*`, `.amarra-field`, `.amarra-label`, `.amarra-error`) and the palette variables from a fresh scaffold's `input.css`, keep `danger`/`success` in `tailwind.config.js` colours, then run `amarra-cais css`. A refreshed kit renders unstyled without them.
- Scaffold pages are app-owned: copy `layouts/app.html` and `pages/*.html` from a fresh scaffold to adopt the new front, or keep yours — the kit styles both.
- `amarra-cais pwa --bump` is optional; the JS bundle banner is the only asset change.

## [0.26.0] - 2026-11-01

### Added

- `amarra-cais doctor` warns when an i18n catalog is missing a key used in templates (`t "…"`) or Go (`t` / `.t` / `.T`). Parity across catalogs is a `[warn]`, never a `[FAIL]` — `Catalog.T` already returns the key (#385).
- Generated auth includes a logged-in password change at `GET`/`POST /settings`. `ChangePassword` updates the hash and revokes that user's sessions in one transaction, then `SignOut` + 303 `/login` — the same contract as reset. `amarra-cais new` and `g auth` both emit it (#386).
- Generated `AGENTS.md` names `internal/models/` as row structs and adds **When this app is more than CRUD**: create `internal/<context>` for invariants; generators do not emit aggregates, domain events, CQRS, or `internal/domain` (#388).
- Website glossary (EN + pt-BR) defines Drive, Frame, Stream, Live, kit, morph, shell, resource, doctor and the rest in one sentence plus the contract page (#387).

### Upgrade

- Minor release: new generator surface (`/settings`) and a new doctor check. Run `amarra-cais upgrade v0.26.0`.
- Apps generated before this with a full auth stack do not pick up `/settings` from `g auth` (it returns when `FindUserByEmail` already exists). Copy `auth_settings.go`, the store methods, the routes and `pages/settings.html` from a fresh scaffold.
- `amarra-cais pwa --bump` is optional; the JS bundle banner is the only asset change.

## [0.25.1] - 2026-10-28

### Fixed

- `amarra-cais pwa` (and `pwa --bump`) no longer recreates `web/static/img/go-on-cais.jpg` when the app deleted it. The welcome JPG is scaffold art written once by `new`; `WriteStatic`, `WriteStaticInertia` and `WriteStaticAmarra` now refresh runtime assets only (#382).
- `pwa.DefaultBrandAssets()` includes `img/go-on-cais.jpg`, so `amarra-cais doctor` warns while the app still ships the scaffold placeholder (#382).

### Upgrade

- Patch release: no public API change. Run `amarra-cais upgrade v0.25.1` and `amarra-cais pwa --bump`; the JPG stays gone if the app removed it. Apps that keep the welcome layout see `img/go-on-cais.jpg` in the doctor brand warning until they replace it.

## [0.25.0] - 2026-10-28

### Added

- `cais.Config.CSPFrameSrc`, read from `CSP_FRAME_SRC`: `SecurityHeaders` now emits `frame-src 'self'` plus the configured hosts, so third-party iframes (video room, map, player) can be embedded (#379). The default `'self'` preserves the previous behavior for apps that do not configure it, while an explicit directive stops the browser from silently falling back to `default-src 'self'`.

### Upgrade

- Minor release because `CSPFrameSrc` is new public API. Run `amarra-cais upgrade v0.25.0` and `amarra-cais pwa --bump` only if the app ships the bundle (`amarra.js`).
- Apps that embed a third-party iframe set `CSP_FRAME_SRC=https://host` (space-separated hosts for several). `frame-ancestors 'none'` and `X-Frame-Options: DENY` stay fixed: this release allows embedding others, not being embedded by other sites.

## [0.24.0] - 2026-10-27

### Added

- `migrate.RollbackOptions` with `RollbackLastWithOptions` / `RollbackLastDirWithOptions`; `AllowRecordOnly` keeps the old behavior of deleting only the `schema_migrations` row (#374).
- Live sends a `resync` message after an inbox overflow: once the queued events drain, the connection renders the current state and reports `lost`. The client morphs the view and emits `amarra:live-resync` with `detail.lost` (#376).
- Live connection state is observable through `data-amarra-live-state` (`connecting`, `open`, `reconnecting`, `failed`, `closed`) and the `amarra:live-state` event (`code`, `attempt`, `retryInMs`, `permanent`, `reason`) (#375).

### Changed

- `amarra-cais db rollback` refuses a migration without a `-- down` section and returns `ErrRollbackWithoutDown`. Removing only the record left the schema behind, so the next apply retried the up SQL and failed on the existing table or column. `--allow-record-only` opts into the old behavior explicitly (#374).
- The Live client reconnects with bounded exponential backoff plus jitter (1s → 30s), resets the attempt count on `open`, treats close codes 1003/1008/1011 as permanent, cancels a pending attempt when the root leaves the document, and keeps one socket per root (#375).

### Fixed

- A fresh scaffold now emits the shipped kit CSS: `tailwind.config.js` scans `./web/templates/**/*.html` plus the module's `pkg/amarra/view/components/**/*.html`, resolved with `go list -m`. Before, 153 kit-only utilities were pruned and `<.input>`, `<.button>` and `<.flash />` rendered unstyled (#372).
- A `form.html` override that reads `.Class` (or `.Id`/`.Target`/`.Novalidate`) no longer 500s inside `{{ range }}`; those attributes are isolated as empty `$vars` like `button` and `nav` already did (#373).

### Upgrade

- Minor release: `db rollback` changes its default contract, and Live adds public API/protocol. Run `amarra-cais upgrade v0.24.0` and `amarra-cais pwa --bump`.
- Copy `shippedKitContent()` from a fresh `amarra-cais new` into `tailwind.config.js` (or run `amarra-cais g component <name>` for every kit component the app uses) and rebuild CSS; otherwise the kit stays unstyled.
- `db rollback` without a `-- down` section now fails; add the down block or pass `--allow-record-only`.
- Live clients no longer retry close codes 1003/1008/1011; listen for `amarra:live-state` and `amarra:live-resync` when the interface needs to surface recovery.

## [0.23.1] - 2026-10-20

### Fixed

- Scaffold `AGENTS.md` and the website docs now state the Drive morph reuse contract: a node with the same `id` in both responses is the same DOM node, so JS listeners and expando properties survive while `value`/attributes come from the new HTML and JS-only `data-*` attributes are removed. The old "orphaned node" guidance was wrong for stable ids, and `dataset.ready` is not a safe init guard because the morph deletes the attribute and the re-init stacks listeners. The docs recommend one-time `document` delegation or explicit teardown (`removeEventListener`, `disconnect`, `cloneNode`) before re-init (#369).

### Added

- A scaffold/docs contract test and a Playwright e2e now pin same-id node reuse, HTML `value`/attribute updates, JS-only `data-*` removal, and listener/property survival. No morph behavior change (#369).

### Upgrade

- Patch release: no public API or runtime change. Run `amarra-cais upgrade v0.23.1` and `amarra-cais pwa --bump`. Apps that guard an `amarra:morphed` re-init with `dataset.ready` should switch to one-time `document` delegation or explicit teardown.

## [0.23.0] - 2026-10-20

### Security

- `middleware.CSRF` no longer exempts every route under `/api/` or any request with an `Authorization: Bearer` header. A session-authenticated route under `/api/` keeps the double-submit check, so a cross-site form cannot mutate with the victim's cookie. Bearer requests skip only when the token matches `ADMIN_TOKEN` (the gate `AdminAuth` enforces) or an explicitly registered `BearerAPI(prefix, verify)`; an invalid Bearer never falls back to the session cookie. The token is validated before content type, so form-encoded machine clients (`curl -d`) keep working (#364).
- `/logs`, `/jobs` and `/_dev/reload` reject `Forwarded`, `X-Real-IP` and any `X-Forwarded-*` header instead of trusting a loopback `RemoteAddr`. A reverse proxy on the same host forwards internet traffic from `127.0.0.1`; `/logs` was exposing request paths and SQL arguments. Direct loopback and SSH tunnels still work (#365).

### Fixed

- Drive saves a non-HTML response to a mutation (POST/PUT/PATCH/DELETE) from the fetched body through a blob URL named by `Content-Disposition`, instead of assigning `location`. The old path discarded the response and made the browser repeat the request as GET, losing filters/body or receiving 405. GET attachments keep native navigation (#366).

### Added

- `middleware.BearerAPI(prefix, verify)` with `CSRFOption` and `BearerVerifier` lets an app declare an API prefix authenticated exclusively by a custom Bearer token. CSRF skips it only when the verifier accepts the token; never register a prefix that also serves session routes (#364).

### Upgrade

- Minor release because the CSRF behavior changes and `BearerAPI` is new public API. Run `amarra-cais upgrade v0.23.0` and `amarra-cais pwa --bump`. Session routes under `/api/` now need `csrf_token` or `X-CSRF-Token`. Bearer clients must send `ADMIN_TOKEN` (set it in development too) or register `BearerAPI(prefix, verify)`. See [security upgrade](docs/security-upgrade.md#csrf-bearer-exemption-364).

## [0.22.2] - 2026-10-16

### Fixed

- Production `StaticForEnv` no longer year-caches unversioned CSS, JS, the web manifest, or `sw.js`. Those URLs stay the same across deploys, so they now send `public, max-age=0, must-revalidate`. Fonts, icons, and images keep the year-long TTL. The service worker network-first fetch for `amarra.js` and `/static/css/` uses `cache: "no-cache"` and still falls back to Cache Storage offline (#359).
- Drive morphs a 404/500 HTML body that contains `#amarra-main` instead of ignoring it. 404 also `pushState`s; 500 does not, so a refresh does not re-POST. Bodies without the marker and network failures emit `amarra:drive-error` with a toast. Mutations are not retried (#360).
- GET Drive forms replace the action query with the serialized fields (native GET semantics) instead of appending. Repeated fields stay repeated; the fragment stays after the query (#361).

### Upgrade

- Patch release: no public API change. Run `amarra-cais upgrade v0.22.2` in existing apps and `amarra-cais pwa --bump`. CSS/JS revalidation is automatic. GET forms that relied on leftover `action` query params should persist those as hidden inputs.

## [0.22.1] - 2026-10-15

### Fixed

- `amarra-cais upgrade` from 0.21.1 to 0.22.0 prints SignOut/`Delete` error handling, `users.is_admin` + `RequireAdmin`, and the `amarra-flash` id. A CHANGELOG `### Upgrade` section without a matching `frameworkMigrations` row now fails the suite (#354).
- `StaticForEnv` in production sends `Cache-Control: public, max-age=31536000` on successful `/static/*` responses and `public, max-age=0, must-revalidate` on `sw.js`. 404s are not long-cached. Development stays `no-store`. HTML from `view.Write` remains `no-store` (#80, #355).

### Added

- `amarra-cais doctor` (and `--mobile`) warns when `web/static/fonts/*.{woff2,woff,ttf,otf}` exceeds 200 KiB so a copied Material Symbols variable file shows up before PageSpeed (#356).

### Upgrade

- Patch release: no public API change. Run `amarra-cais upgrade v0.22.1` in existing apps and `amarra-cais pwa --bump`. Production static cache is automatic; drop app wrappers that only set those headers. `doctor` now flags oversized self-hosted fonts.

## [0.22.0] - 2026-10-15

### Security

- Generated session admin CRUD requires a persisted `users.is_admin` role on every request. Public signup defaults to a non-admin account; the development demo account is an admin. Guests redirect to login and ordinary users receive 403. Missing schemas and database failures deny access (#350).
- Logout and login rotation propagate session deletion failures without clearing or replacing the cookie. Generated handlers return 500 instead of a success redirect and sanitize production errors (#352).

### Fixed

- Legacy SQLite session tables with existing rows migrate atomically using a constant column default and a transactional expiry backfill. Sessions retain `created_at + 7 days`; invalid creation dates expire immediately. Failed backfills roll back safely and migrations are idempotent (#351).

### Changed

- **Breaking API:** `session.Store.Delete(token string)` now returns `error`, as does `session.SignOut`. Custom stores must adopt the new signature and return failures. Login and logout callers must handle errors before reporting success.

### Upgrade

- Minor release because the public session store contract changes. Update the CLI and run `amarra-cais upgrade v0.22.0` in apps. Existing source is not rewritten: migrate `users.is_admin`, protect admin groups with `middleware.RequireAdmin("/login", deps.Store.DB())`, promote only trusted accounts explicitly, and handle `SignOut` errors. See [security upgrade instructions](docs/security-upgrade.md). Refresh vendored assets with `amarra-cais pwa --bump`.

## [0.21.2] - 2026-10-15

### Fixed

- Kit flash uses a stable `amarra-flash` id so Drive removes the notice instead of reusing its DOM node as the next page wrapper. Delayed removal of the old notice cannot remove page content (#345).
- Cancelling a Drive confirmation on a link, form or submit button prevents the native browser action as well as the fetch (#346).
- Live contains panics from initial `Mount` and `Render` in the connection reader, logs the stack and closes only the affected socket with a generic internal error. Other connections and new requests continue serving (#347).
- Drive rechecks navigation ownership after reading a response body, preventing stale HTML, stream operations and history changes after a newer visit completes (#348).

### Upgrade

- Patch release: no new public API or breaking changes. Run `amarra-cais upgrade v0.21.2` in existing apps and `amarra-cais pwa --bump` to refresh vendored JavaScript. Apps overriding `web/templates/components/flash.html` should add `id="amarra-flash"`; delayed dismiss callbacks should query `#amarra-flash` when they run rather than retaining a DOM node across navigation.

## [0.21.1] - 2026-10-13

### Fixed

- `middleware.CSRF` no longer sets `cais_csrf` (or `__Host-cais_csrf`) on the crawler documents: `/sitemap.xml`, `/robots.txt` and `/llms.txt` join `/health`, `/static/` and `/api/` in `skipCSRF`, so they answer without `Set-Cookie`. Google Search Console reads a sitemap that sets a session cookie as a non-public resource and refuses to fetch it ("Não foi possível buscar o sitemap"), even though `g sitemap` already serves it `Cache-Control: public`. The skip is a closed set — an app's own `.xml` route keeps the cookie (#342).

## [0.21.0] - 2026-10-13

### Added

- `amarra-cais dev` reloads templates and the built stylesheet **in-process**: saving `web/templates/**/*.html` re-parses the page set (`view.Renderer.ReloadFromDir`, kit `ExpandAll` + every locale catalog) and the open tab refreshes itself over `GET /_dev/reload`, a dev-only, loopback-only SSE route. No rebuild, no process restart, so live WebSockets and in-flight streams survive an HTML edit; a parse error keeps the last good page set serving (#340). Air now restarts only for `.go` (`include_ext = ["go"]`, `web` in `exclude_dir`), which also stops the Tailwind write from rebuilding the process, and `go run ./cmd/server` without air still reloads HTML/CSS. A `boot` id on the stream tells an open tab that an air rebuild finished, reloading it once.

### Fixed

- `amarra-cais new --minimal` / `--blank` are green under `go test ./...` again: the auth store pair (`internal/store/password_reset.go` + `password_reset_test.go`) is deleted with the auth handlers it belongs to, so `s.FindUserByEmail` is not referenced by a store that never had it. `g auth` adds the files back. The slim layouts also drop the dead `/login` header link and the home boarding CTA — neither variant ships auth routes (#336). `scripts/smoke-scaffold.sh` now runs `go test ./...` on fresh minimal and blank apps, the level `go build ./...` could not catch.
- Drive keeps a `#fragment` through the morph: `visit` carries the requested fragment onto the response URL (fetch never sends one), so `pushState` records `/resumos/x#planos` instead of the bare route, and after a 200 the target is scrolled into view with `getElementById(decodeURIComponent(hash))` — falling back to `scrollTo(0, 0)` when the id is missing. `popstate` keeps the stored `scrollY`, and hash-only clicks on the current route still never fetch (#341).
- `morph` restores camelCase SVG attributes a parser may have lowercased (`viewbox` → `viewBox`, `preserveAspectRatio`, `gradientTransform`, `refX`/`refY`, marker/pattern/filter attributes) on SVG-namespace elements after the morph, dropping the lowercase twin; without it the live `viewBox` was removed and inline SVG stopped painting (#330).

## [0.20.0] - 2026-10-13

### Added

- Scaffolded apps ship the **docs-site design** as their default: harbor night + cream paper with the sea-teal accent, a `--amarra-coral` for the hero lantern, and a Fraunces-first heading stack. `layouts/app.html` links the font and the generated `.env` allows the two hosts (`CSP_STYLE_SRC` / `CSP_FONT_SRC`); delete both to stay strict-CSP and fall back to the system serifs. The `ink`/`foam`/`copper`/`tide` keys stay — the kit classes and `doctor` read them; `copper` now carries the sea teal.
- Shell chrome matches the design: the theme toggle ships a bordered tile with the sun/moon icon of the theme it turns on (CSS-only swap on `html.light`), the brand shows the **installed Cais version** (semver core in the label, full string in the tooltip), and the Drive progress bar/veil, PWA manifest + offline theme color and the `/logs` viewer move from copper to the sea teal.

### Changed

- `amarra-cais new` ships **home + auth + dashboard** only: the Contact feature is gone (handler, model, migration, page, store methods, demo seed and the dashboard "Contacts" stat). The auth migration becomes `001_auth.sql`, and signup/forgot use the new `auth.email_label` / `auth.email_invalid` keys. A contact form is one command away: `amarra-cais g resource contact --fields name:string,email:url,message:text --public`.
- The marketing footer renders for **visitors only** — a signed-in page ends at the sidebar — and sign out sits below the locale/theme controls in the rail.
- `destroy model` and `destroy resource` cover the whole generated surface (see Fixed).

### Fixed

- `g resource` appends the `models` import inside an existing import block: generated store tests failed to build once the scaffold's own `store_test.go` grew an import group.
- `destroy resource` prunes the `models` import it added to `store_test.go` and the limiter var plus `middleware`/`http` imports orphaned by the routes it removes, so the app still compiles right after.
- `destroy model` also removes the generated `<Plural>OrderClause` helper, which otherwise survived as dead code.

## [0.19.1] - 2026-10-08

### Fixed

- `middleware.CSRF`: a machine client (`Authorization: Bearer`, JSON) no longer dies in `403 invalid csrf token` before the handler — `/api/` requests and any Bearer header skip the double-submit check, while classic HTML form posts keep it even with a stray Bearer (#331)
- `amarra.hook.scan(subtree)` no longer disconnects hooks outside the scanned root: a dependent select calling `scan(city)` used to tear down the other selects, the theme toggle and dialog controls on the page; the prune now drops only nodes that left the DOM or vanished from inside the root (#329)
- Drive no longer swallows file downloads: a non-HTML response (PDF/DXF/SVG, `Content-Disposition: attachment`) hands the navigation back to the browser instead of ending as an ignored morph with the click already prevented (#332)

## [0.19.0] - 2026-10-08

### Changed

- Scaffolded `layouts/app.html`: the sidebar is rendered only in the signed-in shell. Anonymous pages keep a header carrying the brand, `<.locale-toggle>`, the theme toggle and the login link; `#amarra-main` drops `lg:ml-60` when logged out, and sign out, locale and theme are pinned to the sidebar bottom (`mt-auto`). The theme control is a single shared const so the two shells cannot drift (#258).
- `g resource` always links the admin CRUD (`/admin/<plural>`) in the sidebar — the signed-in shell has no other entry point — and a `--public` resource labels its public list `(public)` next to it; `destroy` removes both.

### Fixed

- `forms.MakeField` takes `any` and coerces optional pointer fields: a nil `*string` on the New/Edit pages renders empty instead of failing the template conversion (500) on generated admin forms (follow-up to #312).

## [0.18.1] - 2026-10-07

### Fixed

- `hook_select`: a dependent `<select>` that fills its `<option>`s after mount now rebuilds the search list and resyncs the label via a `MutationObserver` on the select's `childList` (#327)
- Scaffold AGENTS corrected: inline page scripts run on a full load only and do **not** re-run on a Drive morph — put behavior that must survive Drive navigation in a static layout script reinitialized on `amarra:morphed` (#325)

## [0.18.0] - 2026-10-07

### Added

- Searchable selects by default: `hook_select` clips the native `<select>` (value/`required`/iOS kept) and injects a trigger + filtered listbox that writes the choice back and fires `change`. Bare `<select>` is auto-enhanced via `registerAuto`, the kit `<.select>` / `fieldSelect` emit `amarra-hook="select"`, coarse pointers keep the OS picker, and `data-amarra-select-search="false"` opts out (#326).

## [0.17.0] - 2026-10-06

### Changed

- Scaffolded `layouts/app.html`: after login the desktop header is dropped and the fixed sidebar becomes the only chrome — brand, routes (`<!-- cais:nav -->`), sign out (now i18n via `t "auth.logout"`) and `<.locale-toggle>` + theme toggle. Mobile keeps a slim header with brand + hamburger. Anonymous pages keep the previous header + rail (#324).

## [0.16.0] - 2026-10-06

### Added

- `amarra-hook="tour"` builtin: data-attribute spotlight/coachmark walkthrough. Container + `[data-amarra-tour-start]` + N x `[data-amarra-tour-step]` (copy via `data-amarra-tour-title` / `-text`); steps run in DOM order, invisible ones are skipped, and the hook injects the overlay + balloon (Anterior / Próximo → Concluir / pular / `n / total`), repositions on scroll/resize (rAF), drives with `→`/`Enter`, `←`, `Esc`, and returns focus to the start button (#322)

## [0.15.0] - 2026-10-06

### Added

- doctor: new check warns on inline `<script>` without nonce, inline handlers (`onclick`, ...), and `serviceWorker.register` without `{ scope: "/" }` (#319)
- doctor: compare the vendored `amarra.js` version marker with the app `go.mod` and point at `amarra-cais pwa` when stale; `upgrade` always prints the refresh step (#320)
- `g resource`/`g sitemap`: public Show by slug (`/{plural}/{slug}`) and public list filters drafts (#313)

### Fixed

- doctor palette: composed colour tokens (`on-surface`, `border-subtle`, `compliance-atencao`) no longer false-positive (#318)
- `g resource` no longer seeds demo data on boot; seeds stay behind `amarra-cais db seed` (#316)
- bulk-select bar in generated admin pages starts hidden (`[hidden]` vs `.flex`) (#314)
- generated forms and admin/public pages no longer leak the light theme (`slate-*`/`bg-white`) into the dark scaffold (#315)

### Removed

- Legacy HTMX runtime: `pkg/cais/htmx.go`, `pkg/cais/htmxattrs`, `csrf.HTMXScript`, legacy assets (`htmx.min.js`, `cais*.js`, `sse-ext`, `idiomorph-ext`), the HTMX branch of `httpx.RenderPageOrPartial`, and the `cais-chat-logic.mjs` bundle (#268). `js-bundle-check` now pins `amarra.js` only. Leftover HTMX apps should migrate to Views + Drive (Cais v0.11 remains the Inertia product).

## [0.14.1] - 2026-10-02

### Fixed

- Kit `<.password>` overlays the eye toggle inside the field (`cais-password-wrap` / `cais-password-toggle`), matching `fieldPassword` (#309).

## [0.14.0] - 2026-10-02

### Added

- Kit `<.locale-toggle>` emits one button per `locales=` / page `.Locales` (comma list or `[]string`; default `en,pt`), labels `EN`/`PT`/`ES`/`ZH`, and sets `data-amarra-skip` so the locale cookie applies on a full navigation (#300).

### Changed

- `cfg.Validate()` requires `PORT` when `ENV=production`, so a missing variable does not bind `:8080` on a shared host. Development still defaults to `:8080` (#303).

### Fixed

- `PORT=4096` (bare 12-factor / PaaS number) is a listen address `:4096`. `:8080` and `127.0.0.1:8080` keep working; junk still fails Validate (#303).
- Kit optional tag attrs (`class`, `click`, `enctype`, …) are empty `$vars` when omitted, so `<.button type="submit">` inside `{{ range }}` does not 500 on `.Click` / `.Class`. Page-data fields (`<.flash />` `.Flash`, pagination `.HasPrev`) stay on `.` (#302).
- Kit `<.form>` writes extra HTML attrs onto the `<form>` (`data-amarra-skip`, `class`, `id`, `target`, `novalidate`), so Drive opt-out and styling reach the real tag (#301).

## [0.13.3] - 2026-10-02

### Added

- CI pins the docs-site kit and hook tables to `pkg/amarra/view/components/` stems and `register()` names in `hook.mjs`; drift names the file, the extra or missing item, and the fix (#295).
- Playwright suite against a freshly generated scaffold covers Drive history, 422 focus, login shell swap, native dialog, Live after morph, Stream reconnect, and production service-worker cache (`make e2e`, artifacts on failure) (#294).

### Fixed

- README kit `<.form>` example no longer duplicates `csrfField`; the kit already injects `csrf_token` from `$.CSRFToken` (#293).
- `g stream chat` patches `"time"` into `internal/store/store.go` so `time.Parse` in the conversation methods compiles.
- `g stream chat` List/Show pass `amarraData` maps so the layout can read `.CSPNonce` and `.CSRFToken`.
- Live morph of a named target uses `outerHTML`, so `g live counter` can replace `#count` without Idiomorph inserting the span into itself.
- Service worker registers with `scope: "/"` and `sw.js` sends `Service-Worker-Allowed: /`, so HTML navigations (offline.html) are in scope (#294).

## [0.13.2] - 2026-10-01

### Changed

- Getting-started, Views and Drive, and the README point at the full kit/hooks tables (`g component --list`) instead of a stale subset.
- Split PWA write/brand, CLI help/`new`, resource test generation, destroy unpatch, admin handler gen, and the Tailwind template out of modules that were near the 500-line cap (#288).

### Fixed

- `view.Write` copies `map[string]any` page data before injecting `CSPNonce`, so a reused caller map is not mutated across requests (#287).
- `cfg.Validate()` fails when an explicit env value is invalid (`MAX_BODY_BYTES` not a positive integer, `PORT` not a listen address, `APP_URL` not an absolute http(s) URL, `TRUSTED_PROXIES` not an IP/CIDR, CSP extras with a line break). Unset variables keep their defaults (#286).

## [0.13.1] - 2026-09-30

### Added

- `sqllog.DB` and `sqllog.Tx` implement `ExecContext` / `QueryContext` / `QueryRowContext` with the same logging as the short methods. `Exec` / `Query` / `QueryRow` delegate to `context.Background()` (#264).

### Changed

- Splash kit+hooks card points at Views and kit / amarra.js and `g component --list` instead of a stale subset (#272).
- Superpowers roadmap Remaining no longer lists shipped work (docs site, esbuild, admin show, PUT/DELETE, CSP nonce); the design spec is no longer Draft (#270).
- `g resource` admin update is `PUT` and destroy is `DELETE` on `/admin/{plural}/{id}`. Edit forms send `_method=put`; delete links use `linkTo` with `method` delete. Create and bulk-delete stay `POST`. Existing apps keep POST until regenerated (#269).
- Getting-started and the splash “One SQLite file” card name the single-writer / Live single-replica ceiling (WAL, `busy_timeout`, `MaxOpenConns(1)`, server + `jobs work` on one file) and point at the Jobs and SQLite explanation (#267).
- Default CSP `script-src` is `'self'` plus a per-request nonce. `view.Write` injects `.CSPNonce` into `map[string]any` page data so the FOUC theme snippet and service-worker inline scripts can run. Apps that still need unsigned inline scripts set `CSP_SCRIPT_SRC='unsafe-inline'` (#263).

### Removed

- Deprecated `middleware.TokenAuth` (it called `cais.Load()` on every request). Use `AdminAuth(cfg)` (#271).
- `pkg/cais/barcode` (Open Food Facts client) and `pkg/cais/money` (`FormatBRL`). The default view and leftover HTMX renderer no longer register `formatMoney`; an app that still needs currency formatting adds a local template func (#265).

### Fixed

- `g resource --public` with a bool field no longer registers an anonymous `POST /{plural}/{id}/toggle`. The public list renders the bool read-only; admin edit still owns the write (#261).
- Development defaults no longer open the camera or `images.openfoodfacts.org`. `Permissions-Policy` is `camera=()` in every env and `img-src` stays `'self' data:` unless `PERMISSIONS_POLICY` / `CSP_IMG_SRC` are set (#262).
- Console example and framework tests use `demo@example.com` / `https://app.example.com` instead of the old PulseFit host (#266).

## [0.13.0] - 2026-09-30

### Added

- Scaffold ships a light/dark toggle in the sidebar (`amarra-hook="theme"`, copy in `layout.theme_light`/`layout.theme_dark`) and moves the palette to CSS variables — `input.css` declares `--amarra-ink`/`-foam`/`-copper`/`-tide` (`:root` dark, `html.light` light) and `tailwind.config.js` reads them as `rgb(var(--amarra-*) / <alpha-value>)`, so the class flip re-themes every kit class; the `theme-color` meta defaults to the dark surface (#258).

## [0.12.3] - 2026-09-30

### Changed

- `amarra-cais new` initializes a git repo and installs the shipped pre-commit hooks when `pre-commit` is on PATH; an app created inside an existing work tree is left to the outer repo, and `--no-git` opts out.
- CI: `Test` runs as a `pkg` / `internal` matrix (`-race` everywhere on main, `pkg` only on PRs), docs-only PRs skip the Go jobs, and Prettier + JS tests + the committed-bundle check move to an always-on `Frontend` workflow.

### Fixed

- `amarra-cais destroy model` drops the model's store methods/interface entries, its `RunSeeds` insert and its `store_test.go` tests, and refuses — naming the caller — while another file still calls them (`internal/handlers/dashboard.go still calls CountContacts — run amarra-cais destroy handler dashboard`) (#245).
- `doctor` palette scan reads only `class` attributes — not `stroke-linecap="round"` and friends — and ignores `fontSize`/`fontFamily`/`boxShadow` keys plus alignment/gradient utilities (`text-center`, `bg-gradient-to-r`), so design-system typography no longer warns as missing colours (#246).
- `amarra-cais css` restamps `styles.css` after a successful Tailwind build, so the doctor staleness check clears even when the build output was byte-identical (a template edit that adds no class) (#247).
- `destroy handler` / `destroy auth` drop the rate-limiter declarations and the auth routes whose only user was destroyed, and prune imports left orphaned (e.g. `strings` after `CreateUser`), so the app builds again right after the destroy (#248).
- Destroy commands keep the generated app buildable end to end: an emptied `internal/store/migrations/` gets the scaffold `001_init.sql` back (`//go:embed migrations/*.sql` would not match) and `routes.go` drops imports only the destroyed routes used (#254).
- Drive forced a full navigation when the response marked a different layout (`data-amarra-layout`) but not when the shell changed inside the same layout: logging in morphed the authenticated page into the anonymous shell until a manual reload. The layout now marks the shell on `<body>` (`data-amarra-shell`, `auth`/`app` from `.Site.LoggedIn`) and Drive reloads on a change (#249).

## [0.12.2] - 2026-09-29

### Added

- Kit `<.accordion>` / `<.collapse>` with native `<details>` / `<summary>`; boolean kit flags such as `open` (#215).
- Kit `<.tabs>` / `<.tab>` with exclusive native `<details name>` (#214).
- Kit `<.switch>` for bool fields as an accessible checkbox (#218).
- Kit `<.drawer>` as a side `<dialog>` using the existing `dialog` hook (#217).
- Kit select stays native with progressive `appearance: base-select`; fields use `:user-invalid` alongside Go `.Errors` (#219).
- Kit `<.tooltip>` with hover and focus-within hint text in the HTML (#216).
- `pkg/cais/fakedata`: gofakeit-backed sample data for seeds and tests — `Name`, `Title`, `Email`, `Sentence`, `URL`, `Date` and `Seed` for reproducible values.

### Fixed

- `amarra-cais new` drops VCS build metadata from the pinned framework version: a dirty dev build pinned `v0.12.1+dirty`, which `go.mod` rejects.

## [0.12.1] - 2026-09-29

### Added

- `PreviewHTML` emits `og:image:width` / `og:image:height` (when set), `og:image:alt` (falls back to title), and `<link rel="canonical">` (#210).

### Fixed

- Generated handler tests load the app i18n catalog instead of the empty framework catalog (#206).
- Kit `locale-toggle` marks the active language for region-qualified locales (`pt-BR`, `en-US`) (#209).

## [0.12.0] - 2026-09-29

### Added

- `amarra-hook="sidebar"`: off-canvas rail toggle (`data-amarra-sidebar-target`, `data-amarra-sidebar-open`, `aria-expanded`, Esc and outside-click close) (#212).
- `amarra-cais doctor` warns when templates use colour tokens missing from `tailwind.config.js` (#207).
- Password-reset tokens stored as SHA-256 digests; reset delivery failure does not enumerate accounts (#222, #223).
- `MAX_BODY_BYTES` total request-body cap before multipart parse (#221).
- Docs site (Starlight EN + pt-BR), harbor landing, and docs boat favicon on `amarra-cais new`.

### Fixed

- Stream no longer opens `EventSource("true")` from the `<html>` boot flag (#204).
- Scaffold gates Dashboard and logout on `Site.LoggedIn`; public `<!-- cais:nav -->` links stay visible (#208).
- Layout sidebar toggle is a 44px button instead of a 10px checkbox label (#212).
- Per-request locale rendering; scaffolded handler store errors sanitized (#127).

## [0.11.0] - 2026-09-19

### Added

- `amarra-cais upgrade [version] [--dry-run]`: bumps `github.com/puppe1990/amarra-cais` in `go.mod` (default `latest`), re-runs `npm install`/`go mod tidy`, runs `doctor`, and prints a curated migration checklist for the version range (#192).

### Fixed

- `amarra-cais dev` Tailwind watch now passes `--minify`, matching `css`/`build` so `styles.css` is not rewritten unminified (#193).
- `amarra-cais pwa --bump` now refreshes the vendored assets before incrementing `CACHE_VERSION`, matching the help text (#187).
- `amarra-cais pwa` preserves existing app-owned brand assets (`manifest.webmanifest`, `offline.html`, `og.png`, icons) and only refreshes the framework runtime; `--force` overwrites them with defaults (#186).
- `amarra-cais server`/`install` rebuild a stale `styles.css` and `doctor` warns when it predates `input.css` or `web/templates/` (#189).
- `amarra-cais doctor` reports the `/jobs` setup with the Store `DB() *sql.DB` requirement and flags `jobsui.Register` when the Store interface lacks it (#194).

## [0.10.0] - 2026-09-17

### Added

- `cache.SetMaxEntries(n)` (default 4096) and `RateLimiter.SetMaxBuckets(n)`: high-cardinality keys evict in batches instead of growing the heap.
- `fsutil.RefuseSymlinkWrite`: CLI and PWA writes refuse symlinked targets or ancestors (`internal/`, `store.go`, `amarra.js`).
- `sqlite.DSN(path)`: pragmas ride the DSN, so driver reconnects keep `foreign_keys` and `busy_timeout`.
- `jobs.WorkerConfig.HeartbeatStore` plus a dedicated liveness pool in the scaffolded worker.
- `live.Hub.Dropped()` counts slow-client drops (logged on the first and every 100th).
- `httpx.ServerError(w, err, cfg)`: sanitized 500s for generated handlers.
- `make js-bundle-check` and a CI step that rebuilds and diffs the committed bundles.

### Changed

- `jobs`: the worker retries transient store errors with exponential backoff, drains handlers before dropping the heartbeat, and `DispatchDue` runs `BEGIN IMMEDIATE`; the recurring scheduler claims each tick with compare-and-set.
- `migrate`: each version is claimed with `INSERT OR IGNORE` and schema setup retries `SQLITE_BUSY`, so concurrent boots (server + worker) stop failing with `UNIQUE constraint`.
- Drive/Frame drop superseded responses (monotonic sequence per document/element); `bulk`, `dialog` and `dropdown` hooks rebind on `amarra:morphed`.
- `netutil.HealthPayload(status, port, env)` omits `lan_urls` in production; `RequireAuth` always redirects 303 for Drive.
- `pagination` clamps `page` to the last page and saturates offsets; generated SQL quotes identifiers and field names are validated (reserved words, `id`/`created_at`, duplicates rejected).
- Generated handlers use `httpx.ServerError`; `UnsafeMessageHTML` maps roles through an allowlist; `linkTo` unchanged.
- `live` hides handler error detail outside development.
- HTMX legacy packages and assets are marked deprecated with removal at v1.0; generators are guarded against emitting `hx-*`.

### Fixed

- Generator patches validate markers before writing and roll back on failure (no more half-patched apps); `MarkFailed` clears `worker_id`/`started_at`; `RelaySSE` logs unsupported `SetWriteDeadline`; the nav hook ignores `#`/fragment links; the password toggle only flips `type=password` fields.
- Files over 500 lines split by domain, with a test enforcing the cap.

## [0.9.0] - 2026-09-16

### Added

- `amarra-cais new` records every generated file in `.cais-generated.json`; `destroy` skips untracked or modified files unless `--force` (missing manifest fails closed).
- `destroy` refuses parents still referenced by other resources and drops orphan `List<Ref>Options`; generators record their own files after gofmt.

### Changed

- Drive morphs remount `data-amarra-stream` and `amarra-live` nodes (rescan on `amarra:morphed`, replaced nodes disconnect) — chat/live reached through a link now connects.
- Service worker skips `no-store`/`private` responses, never falls back to cached pages for navigations or Drive fragments, and clears the cache on `POST /logout`.
- `jobs` worker drains in-flight handlers (bounded by `DrainTimeout`, default 30s) before removing its heartbeat and records the final status with a detached context.
- `linkTo` allowlists `http`, `https`, `mailto`, `tel` and relative hrefs; unsafe schemes (e.g. `javascript:`) render `href="#"`.

### Fixed

- Kit tags accept hyphenated attributes (`data-*`, `aria-*`): expansion maps them to `attr_*` variables instead of failing the template parse at boot.
- `g resource`: prefix collisions no longer skip store patches (`post_comment` → `post`); bool-only fields compile; `references` without the generated parent fails early pointing at the parent command.
- `destroy`: removing `boolInt` no longer corrupts `store.go`.
- `jobs`: handler panics fail the job instead of killing the worker; orphaned jobs at `max_attempts` become `failed` instead of looping forever.
- `Live`: events broadcast before the join handshake are dropped and `Mount` is serialized before `Handle`.
- SSE: lone `\r` in payloads is folded into `data:` lines; `WriteOp` rejects unknown op kinds.

### Security

- `g`/`destroy` reject names that resolve outside the app dir (path traversal); write/remove helpers refuse escaping rel paths.
- `/jobs` rejects requests carrying forwarding headers, so a same-host reverse proxy cannot expose the dashboard.
- Scaffold `.gitignore` ignores `.env`/`.env.*` while keeping `.env.example`.
- `linkTo` neutralizes `javascript:`/`vbscript:`/`data:` hrefs.
- SSE CR field injection and service-worker caching of authenticated HTML (`no-store`) closed.

## [0.8.1] - 2026-09-16

### Changed

- Drive veil transition swaps the favicon for a system-color spinner (copper `#c9893a`, same as the progress bar): no icon lookup, no image request.

## [0.8.0] - 2026-09-16

### Added

- `amarra-cais g sitemap`: scaffolds blog posts (title/slug/body/published, public + paginate + seed) plus a dynamic `/sitemap.xml` (static `/` + `/posts` plus published posts with lastmod, XML-escaped, 1h cache). Reruns reuse; friendly error when posts lacks slug/published.
- Drive default transition: soft dark veil + the current favicon (`link[rel=icon]`, fallback `/static/icons/icon.png`) pulsing center-screen beside the progress bar. No layout change; honors `prefers-reduced-motion`.

### Changed

- `g resource` rows use an Edit button plus a trash icon opening a native "Delete this …?" modal (index and show). The Actions dropdown, confirm-via-link, and the show's unconfirmed Delete are gone; row confirms post via Drive link (no nested forms inside bulk-delete).
- Auth pages (login, signup, forgot, reset) center on screen (`min-h-[calc(100vh-12rem)]`, same as home).

## [0.7.0] - 2026-09-16

### Added

- Scaffold shell troca a nav horizontal por sidebar fixa à esquerda (`fixed w-60`, drawer no mobile via checkbox + `peer-checked`): nasce com Dashboard + logout + locale-toggle, `<!-- cais:nav -->` dentro para `g resource --public`; full, minimal e blank idênticos (a faixa vazia do `--minimal` deixa de existir).
- `amarra.js` avisa no console quando uma resposta Drive 200/422 não tem `#amarra-main` extraível (HTML desbalanceado), com status + URL (#83).

### Fixed

- `amarra-cais new` gera `package.json` com script `build` (Tailwind `input.css` → `web/static/css/styles.css --minify`) para o CSS chegar ao deploy (#82).

### Documentation

- `AGENTS.md` do scaffold: scripts inline re-executam a cada morph — usar IIFE (sem `let`/`const` global) e event delegation no `document` com flag `window` (#84).

## [0.6.1] - 2026-09-16

### Fixed

- `view.Write` defaults dynamic pages to `Cache-Control: no-store` so browsers never heuristically cache HTML + inline scripts (stale clicks after deploy). Opt out via `Page.CacheControl`, a preset `Cache-Control`, or a preset `ETag` (httpx 304 list flow keeps working) (#80).

## [0.6.0] - 2026-09-16

### Added

- Scaffold `AGENTS.md` documents the fullbleed page pattern: Drive only swaps `#amarra-main`, so page-owned chrome (landing header/footer, dashboard sidebar) must live inside it — next to the nav hook (#27), skip opt-out (#31), and second layout (#66) references (#76).

### Fixed

- `amarra-cais dev` restarts no longer leave `tmp/main` zombies holding `:8080` and `data/app.db`: the generated `.air.toml` sets `send_interrupt` + `kill_delay`, and the generated `cmd/server/main.go` shuts down gracefully via `signal.NotifyContext` + `RunContext` (#77).

## [0.5.2] - 2026-09-15

### Fixed

- `amarra-cais new app --minimal` (and `--blank`) produced an app that did not compile: `//go:embed migrations/*.sql` matched no file because the scaffold shipped only `.gitkeep`. Both scaffolds now ship `001_init.sql` with the `-- up` / `-- down` markers, and a compile smoke covers both variants (#74).

## [0.5.1] - 2026-09-15

### Fixed

- Kit attributes interpolate template actions and mixed text: `<.stat value="{{ .Power }} kWp" />` renders `5 kWp` instead of printing `{{ .Power }} kWp` to the user; a control action (`{{ if }}`) in an attribute value fails at boot naming the component and attribute (#72).

## [0.5.0] - 2026-09-15

### Added

- `r.NotFound(handler)` serves unmatched routes and the path-param parse failures (`IntParam`, `StringParam`, …) with the app's own page; the handler runs with the router middlewares and owns the status (#62).
- `amarra-cais g component <kit-name>` seeds the shipped kit markup, so an app restyles the real contract (attributes, error slot, hooks) and keeps the kit stem (`locale-toggle.html`); `amarra-cais g component --list` prints the 16 overridable components (#63).
- `amarra-cais doctor` warns while `web/static/icons/*` and `og.png` are still the scaffold placeholders (#64).
- The template loader contract is documented in `AGENTS.md` and in the scaffold README: nested pages are addressable as `blog/post`, partials and components are flat, and an unknown `<.x>` fails at boot (#65).

### Changed

- `writeView` takes the layout before the name — `writeView(w, r, views, cfg, layout, name, data, status)` — so an app with a second layout renders through the shared helper instead of bypassing it (#66).
- Scaffolds ship neutral placeholder brand assets instead of the framework marks, and the manifest splits `any` (192 + 512) from a dedicated padded `maskable` entry (#64).

## [0.4.0] - 2026-09-15

### Added

- `amarra-cais doctor --mobile` reads Google Fonts from `web/templates/**` as well as `input.css`, and passes when `CSP_STYLE_SRC` / `CSP_FONT_SRC` cover the referenced hosts (#57).

### Fixed

- `amarra-cais install` runs `npm install --include=dev`, so `NODE_ENV=production` no longer skips `tailwindcss`/`prettier`; a failed Tailwind build fails the command instead of exiting 0 on an unstyled app (#54).
- A fresh scaffold passes the Prettier job shipped in its own CI: `.prettierignore` skips `web/static/` (built CSS + vendored PWA assets) and the `AGENTS.md` / `README.md` templates are formatted (#55).
- `amarra-cais new` no longer writes a machine-local `replace` into `go.mod` when it finds a sibling Cais checkout (#56).

### Changed

- `amarra-cais new` links the local framework only through `CAIS_REPLACE`, and prints the "do not commit this replace" notice when it does; `amarra-cais link` still discovers a sibling checkout on purpose (#56).

## [0.3.0] - 2026-09-11

### Added

- `amarra-cais g resource` admin index uses bulk select-all, row `dropdown`, and a native `dialog` for bulk delete; `POST /admin/{plural}/bulk-delete` (#36).
- Kit `<.input type="file">` (`accept`, no `value`) and `<.form enctype="multipart/form-data">` (#43).
- Scaffold dashboard KPIs use kit `<.stat>` (#42).
- CI smoke compiles a generated resource with FK + `--public` + `--paginate` (#34).
- `amarra-cais doctor` FAILs on `hx-*` in templates and `gonertia` in `go.mod` (#40).

### Fixed

- Table sort links keep `q` and drop `page` via `sortHref`; generated admin tables pass `base` (#35).
- Kit `<.form>` slots no longer duplicate `csrfField` (login, contact, dashboard, stream chat) (#37).
- Empty resource indexes render `<.empty>` instead of a hollow table plus empty state (#38).
- `toSnake("Category")` is `category`; `BlogPost` is `blog_post` (#39).
- Theme hook writes `[data-amarra-theme-label]` and does not wipe SVG children with `textContent` (#41).
- Optional form `enctype` is bound as `$enctype` so `<.form>` inside `{{ range }}` does not 500 (#43).

## [0.2.2] - 2026-09-10

### Fixed

- Worker registers `PruneFinished` recurring before the first heartbeat, so a live worker is not visible while `recurring_tasks` is still empty (Linux CI flake).

## [0.2.1] - 2026-09-10

### Fixed

- Reference parent model lookup uses `category.go`, not `Category.go` — `toSnake("Category")` does not lowercase, so Linux CI 404'd the file and `List*Options` always queried `name`.

## [0.2.0] - 2026-09-10

### Added

- Kit `<.table>` with server-side sort headers (`?sort=` / `?dir=`, `aria-sort`) (#18).
- Kit `<.filters>` GET form (search + hidden sort/page) (#19).
- Kit `<.stat>` KPI card and `<.empty>` empty state (#20).
- Kit `<.password>` with eye toggle wired to `amarra-hook="password"` (#29).
- Hooks: `dialog` (native `<dialog>`), `dropdown`, `bulk` (select-all on the current page), `nav` (re-sync active link after Drive morph) (#21, #22, #23, #27).
- Theme hook: storage key, class, colors, and labels from `data-amarra-theme-*` (#30).
- Password hook: sibling input fallback, `aria-label` swap, `data-amarra-password-icon` (#28).
- `amarra-cais g resource` admin/public indexes use the kit (`<.filters>` / `<.table>` / `<.empty>` / `<.pagination>`) with search + sort (#24).

### Fixed

- `Router.Get("/")` is no longer a ServeMux catch-all; root is registered as `/{$}` so `/.env` and unknown paths 404 (#32).
- CSRF middleware parses multipart bodies via `ParseFormOrJSON` so classic file uploads are not 403 (#26).
- `ParseFormOrJSON` rewinds JSON bodies so CSRF and the handler can both read the payload.
- Kit `<.pagination>` joins a bare Base with `?page=` (not `&page=`).
- Reference `List*Options` SQL and parent seed literals use the parent `name` or `title` column, not both.
- Generated public `--paginate` List no longer emits an undefined `Total` when there is no int column.

### Changed

- Generators and kit no longer emit the no-op `data-amarra-drive="true"`; Drive is opt-out via `data-amarra-skip` (#31).
- Kit `<.form>` / locale-toggle read CSRF from the root (`$.CSRFToken`) so nested slots work.

## [0.1.0] - 2026-09-05

### Added

- Amarra Live WebSocket hub at `GET /amarra/live` (`Mount`/`Handle`/`Render`, CSRF join, MaxConns, idle ping, in-process `Broadcast`).
- JS auto-connect for `[amarra-live]`; `amarra-click` / `change` / `submit` inside the live root go over WS.
- `amarra-cais g live <name>` counter view; `amarra-cais g stream chat --live`.
- Stimulus-shaped `amarra-hook` registry (`connect` / `updated` / `disconnect` / `handleEvent`) plus clipboard, password reveal, color-scheme, and client reveal/toggle builtins (#5, #7).
- Kit `<.locale-toggle />` (Drive POST `/locale`) and configurable i18n cookie name (`SetCookieOpts`, `CatalogForRequestNamed`) (#6).
- Drive: title/CSRF head merge, progress bar, `data-amarra-confirm`, `data-amarra-method` / `_method`, `data-amarra-disable-with`, 422 `aria-invalid` focus, scroll restore.
- Frame: `data-amarra-frame` targeting from links, `loading="lazy"`.
- Stream: `stream.WriteHTTP` (`text/vnd.amarra-stream`) and `before` / `after` ops.
- Live socket `Patch` / `Navigate` / `Stream` / `Push`; JS `amarra-debounce`, `amarra-click-loading`.
- Kit: `<.form>` injects CSRF; `<.select>` / `<.textarea>` / `<.checkbox>`; `linkTo` dict opts (`method`, `confirm`, `frame`).
- `docs/migrate-inertia.md` — Cais Inertia → Amarra rewrite guide; `doctor` vite FAIL points at it (#8).

## [0.0.3] - 2026-09-05

### Removed

- Generated `input.css` no longer ships dead `.htmx-*` / indigo auth-screen utilities.
- `/logs` no longer loads `htmx.min.js`; it polls with `fetch("/logs?partial=1")`.
- Dev banner no longer mentions Vite.
- `g resource` / `g stream chat` nav links no longer emit `use:inertia` or indigo classes.

### Changed

- Auth, contact, dashboard, kit button/input/pagination, and PWA theme use ink/foam/copper instead of the old indigo cards.

## [0.0.2] - 2026-09-05

### Changed

- Harbor greeting on `amarra-cais new`: ink/foam/copper shell, “You made landfall.” / “Você atracou.”, Come aboard CTA, and a manifest ticket with the first generator command.
- Layout header links to `/login`; home/contact/dashboard set `ActiveNav`.

## [0.0.1] - 2026-09-05

First public cut of **amarra-cais**: HTML-first fork of Cais. Generated apps use Amarra Views + Drive (no Inertia/Svelte/Vite). Live is a 501 stub.

## [0.11.0] - 2026-08-28

### Added

- `GET /jobs` queue dashboard (`pkg/cais/jobsui`) — localhost only, all envs; retry/discard failed jobs; job detail; kind filter; prune finished; worker heartbeats (#185).
- Jobs inspect APIs: `List` (status/queue/kind), `Get`, `RetryFailed`, `Discard`, `ListScheduled`, `CountByQueue`, `PruneFinished`, `TouchWorker` / `ListLiveWorkers`, `RequeueOrphaned` (#185).
- Worker heartbeat (`job_workers`) so `/jobs` shows live processes; `RequeueOrphaned` skips in-flight jobs of live workers (#185).
- Built-in `PruneFinished` job (daily 04:00 UTC when a worker runs) plus `cais jobs prune [--older 24h]` (#185).
- `cais jobs retry|discard <id>`; `cais jobs status` prints workers (#185).
- `cais routes` lists `/jobs` when `jobsui.Register` is in `app.go` (#185).
- Boot banner lists `http://127.0.0.1:<port>/jobs` (#185).
- `cais doctor` checks `jobsui.Register` in `app.go` (#185).
- Dashboard warns when two workers share one SQLite file (#185).

## [0.10.0] - 2026-08-25

### Fixed

- `cais g auth` compiles on minimal/blank apps: routes patched via the AST helper, `errors` import ordered correctly, dev demo user seeded so generated auth tests pass (#166).
- SSE `WriteEvent` splits multi-line payloads into `data:` lines — newlines in chat HTML no longer truncate events or let user text forge extra SSE events (#167).
- `cais destroy` unpatches via `go/ast`: exact statement/name removal only; user comments, custom `/admin/<plural>` routes and lookalike methods survive (#168).
- `ClientIP` walks `X-Forwarded-For` right-to-left; leftmost entries were spoofable to evade rate limits (#170).
- `mail.SMTPSender.Send` rejects CRLF header injection and invalid recipients via `net/mail.ParseAddress` (#171).
- Jobs stranded in `running` by a crashed worker are requeued on worker boot (`Store.RequeueStuck`) (#172).
- CSRF cookie uses the `__Host-cais_csrf` prefix when secure (production); generated Inertia apps pick the matching `xsrfCookieName` per Vite `PROD` (#173).
- Low-severity batch: atomic devlog default buffer, mutex-guarded jobs `Registry`, recurring enqueue + `last_run` in one transaction, cache sweep past 1024 keys, rune-safe `chat.Truncate`, `Recover` logs stack traces, destroy/stream patches propagate I/O errors (#174).

### Added

- `cais destroy resource|model|handler` warns before deleting files modified since generation. Generators record SHA-256 hashes in `.cais-generated.json`; `--force` overrides (#169).

### Changed

- `middleware.Flash` takes a config (`Flash(cfg)`) so flash deletion cookies mirror the production `Secure` flag (#174).

## [0.9.0] - 2026-08-25

### Added

- `pkg/cais/i18n` — per-request catalog: `NormalizeLocale`, `CatalogForRequest` (`?lang=` then `cais_locale` cookie then fallback), `LocaleMiddleware`, `CatalogFromRequest`, `SetCookie`. Accept-Language stays out of scope (#160).
- Locale tags `es` and `zh` in `normalizeLocale`.
- `cais.Load()` reads `.env` when present (`pkg/cais/dotenv`); does not override process env (tests, systemd, CI). Doctor shares the same parser (#153).
- `cais doctor` warns (fails when `CI=true` / `GITHUB_ACTIONS=true`) if `go.mod` still has a local `cais link` replace; `cais link` says not to commit it (#154).
- `cais new` ships `AGENTS.md` with the app (#150).
- Auth pages use shared `AuthLayout` (centered) by default (#151).
- Password inputs default to show/hide eye (#137).
- `cais routes` / router panic hint when two ServeMux patterns collide (#145).

### Changed

- Scaffold handlers are **Inertia-only** (no HTMX HTML fallbacks in home/contact/auth/dashboard templates) (#138).
- `cais g auth` writes Svelte pages (`Login`/`Signup`/…) instead of `web/templates/pages/*.html`.
- `cais destroy auth` removes Svelte auth pages (and leftover HTMX login HTML if present).
- Framework repo is CLI + `pkg/cais` only — smoke production boots a scaffolded app via `cais new` (#138).
- Flash on Inertia redirects uses `flash.Set` cookies, not `inertia.SetFlash` (#143).
- Scaffold `go.mod` default pin when CLI is `dev`: `v0.9.0`.

### Fixed

- `cais doctor` fails (not a warning) when an Inertia app has no `web/static/build/assets/main.js` — scaffold `.gitkeep` is not a bundle (#159).
- `cais build` / Vite step fails if `npm run build` did not emit `web/static/build/assets/main.js` (#159).
- `cais new --help` / `-h` print usage and do not create a directory; unknown flags error instead of becoming the app name (#158).
- Fresh `cais new` apps pass their own CI: goimports local-prefixes, unused `bootstrap()`, console `log.Fatal` after defer, Prettier on Vite JS configs (#157, #152).
- `cais doctor` / install / server detect unbuilt `styles.css` and auto-build on install/server (#144).

### Removed

- **Dogfood app** from this repository (`cmd/server`, `internal/app|handlers|store|models|db`, `web/` SPA) (#138).
- Root Vite/Svelte/Tailwind dogfood tooling (apps bring their own via `cais new`).

## [0.8.1] - 2026-07-27

### Added

- `cais doctor` — **cais CLI version** check: warn when installed binary is older than `go.mod` or predates Vite watch (`≥ 0.8.0`)
- `cais dev` — warn on CLI/module version mismatch; explicit SPA-not-watched message if Vite watch did not start
- `pkg/cais/pwa.SyncServiceWorker` — migrate existing apps to network-first `/static/build/` + `/static/css/`
- `cais pwa` — always re-syncs `sw.js` (Inertia apps use `InstallForInertia`); prints migration message
- Docs: Svelte 5 + `useForm` reactive-write footgun (local state + assign on submit)
- README: reinstall CLI after tag (`go install …@v0.8.1`)

### Changed

- Dev banner lists Vite (`build --watch`) alongside air/Tailwind so stale CLIs are obvious
- Scaffold `go.mod` default pin when CLI is `dev`: `v0.8.1`

### Fixed

- Packaging gap after #128: vite watch + network-first SW were on `main` only until this tag (#132)
- Existing apps stuck on cache-first SW can upgrade with `cais pwa` without hand-editing (#135)

## [0.8.0] - 2026-07-12

### Added

- `internal/cli/frontend.go` — detect Vite apps; `cais build` runs `npm run build` when present
- `cais dev` and `make dev` — initial Vite build plus `vite build --watch` for Svelte pages
- `cais g resource` on Inertia scaffolds — Svelte admin CRUD (`Admin*.svelte`), Inertia handlers, and public list pages instead of HTMX templates
- `web/src/components/AppLayout.svelte` — shared nav, flash, and slot for Inertia pages
- `cais new` scaffolds `AppLayout` with `<!-- cais:nav -->` marker for public resource link patching
- Home handler passes translated `labels` props to the Svelte home page (i18n keys + formatted subtitle)
- Pre-commit hook runs `npm run test:fe` on `*.{js,mjs,svelte}` changes

### Changed

- `AGENTS.md` — Inertia + Svelte conventions, Vite build path, expanded CLI generator layout table
- `home.stack` locale — `Go · Inertia · Svelte · SQLite` (was HTMX/Tailwind)
- Public nav patching prefers `AppLayout.svelte` over `Home.svelte` on Inertia apps
- Dogfood app removes legacy HTMX page templates (`web/templates/pages/*.html`)

## [0.7.0] - 2026-07-05

### Added

- **Inertia + Svelte default frontend** — `cais new` scaffolds gonertia, Vite, and Svelte 5 pages (`Home`, `Contact`, `Login`, `Dashboard`, auth flows)
- `cais g handler` / `cais g page` — generate Svelte pages in `web/src/pages/`
- Inertia integration tests (`X-Inertia: true`, validation 422, redirect 303) in `internal/app/app_test.go`
- Vitest + Testing Library for Svelte pages (`npm run test:fe`)
- CI builds Vite assets before `go test`
- `pkg/cais/cache`: `Key(parts ...any)` and `Hash(v any)` — stable key building and short content hashing. Helps avoid embedding full lists (e.g. 80 sessions) in cache keys for list pages.
- `pkg/cais/httpx`: `NotModified(w, r, etag)` and `SetETag(w, etag)` — simple ETag / 304 conditional response support for cacheable pages and lists.

### Added

- `pkg/cais/chat`: `Truncate`, `SafeMessageBubble`, `TrimForDisplay`, `MaxMessageChars` — server-side safety and perf for large/polluted agent histories (addresses loading 1-2s, 500s on huge turns)
- `cais g stream chat` scaffold now demonstrates TrimForDisplay + SafeMessageBubble in Show/ListMessages/Stream
- `pkg/cais/chat`: `UnsafeLiveHTML` + `UnsafeMessageHTML` + `WriteUnsafe*` helpers — enables first-class streaming agent UIs with rich pre-rendered content (Markdown, media) in #chat-live and #chat-stream without duplicating bubble wrappers in the app.
- `pkg/cais/sqlite` package docs — WAL / busy_timeout guidance for SSE chat apps
- README — `testutil` chat assertion examples
- `cais.js`: remove optimistic user bubbles on SSE error/close + when assistant streaming starts; `window.caisRemoveOptimisticUserBubble` (better rollback during streaming for #86)
- `pkg/cais/chat`: `DetailBubbleWithTitle`, `ToolCallBubble`, `ToolResultBubble` — basic primitives for tool-calling, permissions flows and distinguishing tool output (#87)
- `pkg/cais/chat`: `SelectWindowWithLastUser` — robust history window with pinned last user (for #85)

### Added

- `testutil.AssertHTMLContains` / `testutil.AssertChatMarkers` — chat handler HTML assertions
- `cais dev` auto-bumps PWA `CACHE_VERSION` when `sw.js` is present
- `cais doctor --mobile` — chat enter-submit JS (`bindChatEnterSubmit`) and chat form CSS checks
- `cais g stream chat` handler tests — Show 404, PostMessage user bubble, `AssertChatMarkers`

### Added

- `cais.js` `bindChatEnterSubmit` — delegated Enter-to-send on `form[data-cais-chat-form]` (Shift+Enter newline)
- `cais.js` `dedupOptimisticUserBubble` — drops optimistic user bubble when server partial already includes it
- Chat form submit CSS — `inline-flex` button + scoped `htmx-indicator` / `htmx-request-hide` swap

### Changed

- `hxChatForm` no longer uses inline `hx-on:keydown` or `this.reset()` — input clear and Enter handled in `cais.js`
- `cais g stream chat` submit button uses `htmx-request-hide` + `htmx-indicator` pattern
- `cais g stream chat` uses mobile `cais-chat-shell` layout (sticky footer, viewport height)
- `#chat-messages` includes `overflow-x-hidden` — `cais doctor --mobile` warns when missing
- `finalizeChatStream` runs after `#chat-history` swaps; `pruneEmptyChatNodes` removes empty SSE slots

### Added

- `chat.DetailBubble` — collapsible tool/log output for agent streams

### Added

- `hxChatForm` calls `window.caisFinalizeChatStream` before submit to merge SSE stream slots
- `cais doctor --mobile` — chat agent JS finalize check and `#chat-messages` scroll container check
- `cais g stream chat` demo uses `pkg/cais/chat` — `event: stream` typing preview + timestamped `event: message`
- Scaffold `input.css` — generic chat styles (`.cais-chat-scroll-down`, `.cais-msg-time`, `.cais-thinking-dots`)
- `cais.js` agent chat module — `finalizeChatStream`, device-local timestamps, stick-to-bottom scroll, poll guard (opt-in `data-cais-chat`)
- `chat_sse_agent.html` partial — multi-slot agent chat (`#chat-history` + `#chat-stream` + `#chat-live`, `data-cais-chat`)
- `pkg/cais/chat` — generic SSE chat HTML helpers (`LiveBubble`, `MessageBubble`, `ThinkingHTML`, `WriteStream`, `WriteMessage`)
- `pkg/cais/stream` — `Flush`, `RelaySSE`, and `RelayAndCopy` for HTMX SSE through middleware-wrapped `ResponseWriter`s
- Logger skips misleading `Completed` log line for `/stream` and `/event` paths
- `cais.js` reconnects SSE after `hx-boost` swaps (`data-cais-sse-persist`, `htmx:sseClose` handler)
- `hxChatForm` template helper — Enter-to-send chat forms with thinking indicator
- `chat_sse.html` partial — `#chat-thinking` indicator and optional `data-cais-poll-url` fallback
- `cais g stream chat` — conversations + messages migration, SSE handler, HTMX chat UI
- `netutil.HealthPayload` — `/health` exposes `lan_urls` for mobile testing
- `cais doctor --mobile` — chat SSE pattern, SSE reconnect JS, health `lan_urls` checks
- `{{ flashMessage .Flash }}` template helper in `pkg/cais/forms`
- `cais pwa [--bump]` — refresh PWA assets; `--bump` increments `CACHE_VERSION` in `sw.js`
- `cais doctor --mobile` — flash template, Google Fonts CSP, and PWA cache version checks
- `boot.Print` LAN URL line via `pkg/cais/netutil`
- `cais.PortBusy` and dev-server warning when the configured port is already in use
- `cais.StringParams` — ergonomic two-param routes without nested `StringParam` callbacks
- `cais.IntStringParams` — int + string path params in one wrapper
- `cais link [path] [--unlink]` — go.mod `replace` for local framework development
- Scaffold partial `chat_sse.html` — append-only SSE chat pattern (`#chat-history` + `#chat-sse`)
- `cais doctor` warns when `sse-ext.min.js` is installed but `WriteTimeout > 0`

### Changed

- Scaffold and reference app default `WriteTimeout: 0` so long-lived SSE connections are not killed at 30s
- Scaffold uses system font stack (no Google Fonts `@import`) to avoid CSP console errors
- Scaffold layouts use `{{ flashMessage .Flash }}` instead of struct stringification

## [0.6.0] - 2026-07-04

### Added

- `pkg/cais/barcode` — Open Food Facts lookup client
- `pkg/cais/money` — `FormatBRL` for cent-based prices
- `middleware.LoadUserStats` / `UserStatsFrom` — gamification chrome in layouts
- `meta.Site.LoggedIn` — session flag for layout auth chrome
- `Config` security knobs: `PERMISSIONS_POLICY`, `CSP_MEDIA_SRC`, `CSP_CONNECT_SRC` (camera + barcode scan in PWA)
- `Router.StaticForEnv` — `no-store` for static assets in development
- `NewRendererForEnv` — disk template reload in development
- Scaffold partials: `icons.html`, `nav_links.html` on `cais new`

### Removed

- `cais g app supermarket` and `internal/cli/app_templates/supermarket/` — app UI belongs in apps, not the framework
- `pkg/cais/ui` — nav/icon HTML helpers (use app templates instead)

## [0.5.0] - 2026-07-03

### Added

#### HTMX UX (app shell)

- `pkg/cais/ui` — `navTab`, `makeNavTab`, `icon` helpers; `Site.ActiveNav` for tab highlighting
- `pkg/cais/htmxattrs` — `hxForm`, `hxDelete`, `hxBoostLink`, `hxPaginate`, `hxMorphOuter`
- Idiomorph extension bundled for `hx-swap="morph"` (`hx-ext="morph"` on layout body)
- Supermarket-style scaffold layout with `#cais-nav`, `#cais-main`, and hx-boost navigation
- Resource generator HTMX admin CRUD (inline delete, form partials, `RenderPageOrPartial` on 422)
- HTMX pagination with morph swap for admin and public lists (`--paginate`)
- `float` / `float?` field type in `cais g resource`
- `cais.SetToast`, `SetFocus`, `SetRetarget`, `SetTrigger` response header helpers

#### Security & sessions

- Session expiry in SQLite (`expires_at`, 7-day TTL, reject expired `Get`)
- `session.PruneExpired()` and `cais db prune-sessions`
- Secure cookies in production (`Config.CookieSecure()`, `session.CookieOptionsFromConfig`)
- Security headers middleware (`middleware.SecurityHeaders`) — CSP, HSTS, X-Frame-Options, Referrer-Policy
- Per-IP rate limiting (`middleware.NewRateLimiter`) on login and contact POST routes
- Trusted proxy support (`TRUSTED_PROXIES`, `middleware.ClientIP`)
- Production error sanitization (`Config.SanitizeErrors()`, `httpx.RenderOrError`)
- CSRF protection (`middleware.CSRF`, `meta.WithCSRF`, double-submit cookie)
- Session auth scaffold (`cais g auth`, login/logout, protected dashboard)
- Flash messages (`pkg/cais/flash`, `middleware.Flash`, one-shot redirect feedback)

#### HTMX & UI

- `httpx.RenderPageOrPartial` for HTMX-aware form responses
- `cais.js` — CSRF header injection, focus restore, optimistic toggles
- HTMX swap/loading CSS utilities (`.htmx-swapping`, `.htmx-settling`, `.htmx-request-hide`)
- `cais.SetTrigger` and `cais.SetRetarget` response helpers
- Optimistic bool toggles in generated resource admin (`data-cais-optimistic="toggle"`)
- Contact form HTMX polish (loading indicator, swap transitions)

#### Forms & validation

- `validate.FieldErrors` map with `Add`, `Has`, `First`, `Any`
- `validate.MinLength` and `validate.MaxLength`
- `pkg/cais/forms` — `csrfField`, `fieldError`, `makeField`, `fieldInput` template helpers
- `forms.FieldData` for labeled inputs, textareas, and checkboxes with inline errors
- `fieldSelect`, `makeSelectField`, `makeSelectFieldPtr` for foreign-key dropdowns
- Resource generator `category_id:references` and `category:belongs_to` field types (FK migration, `ListCategoryOptions`, admin select)

#### Router & render

- `Router.Put` and `Router.Patch` methods
- Partials parsed into the page template tree (`{{ template "name" . }}` works in pages and layouts)
- `pkg/cais/pagination` — offset/limit helpers for list pages
- `pkg/cais/cache` — in-memory TTL cache (`New`, `Get`, `Set`, `Delete`)

#### i18n

- `pkg/cais/i18n` — key-based locale catalogs (`LOCALE=en` default, `LOCALE=pt` supported)
- Template funcs `t`, `htmlLang`, `ogLocale` registered on the renderer
- i18n wired through scaffolds, handlers, and `meta` OG locale defaults

#### Background jobs

- `pkg/cais/jobs` — SQLite-backed queue (enqueue, delay, worker, dispatcher)
- Recurring cron scheduler (`recurring_tasks`, `jobs.RunScheduler`)
- `cais jobs work [--queues ...] [--concurrency N]` and `cais jobs status`
- `cais g job <name> [--cron "0 3 * * *"]` — scaffolds handler, registry, and `cmd/worker`
- Built-in `PruneSessions` job handler
- Jobs migration (`003_jobs.sql`, `004_recurring_tasks.sql`)

#### CLI — generators

- `cais g resource` defaults to session auth (`--admin-auth session|bearer`)
- `cais g resource --paginate` — admin index pagination (25/page, HTMX controls)
- `cais g resource --force` — overwrite existing generated files
- Resource admin show page (handler, template, route, tests)
- `cais g model` — model struct + migration + store methods (no handlers/UI)
- `cais g --dry-run` on all generators (resource, model, handler, page, migration, auth, console, ci, job)
- `cais destroy [--dry-run]` — resource, handler, model, auth, migration (unpatch routes, store, seeds, nav)
- `cais g ci` — add GitHub Actions, pre-commit, golangci-lint, Prettier to existing apps
- `cais new --module <path>` — override Go module path
- Nav marker `<!-- cais:nav -->` for reliable public link patching
- AST-based route patching (`internal/cli/patch`) via `insertBeforeFunctionEnd`
- `nextMigrationFile` — sequential migration numbering across generators
- Migration `-- up` / `-- down` sections in generated SQL files
- Welcome screen and i18n catalogs in `cais new` scaffolds

#### CLI — database & tooling

- Versioned migrations (`pkg/cais/migrate`, `cais db migrate`, `cais db status`)
- `cais db rollback` — roll back last migration (runs `-- down` SQL when present)
- `cais db seed` and `cais db seed --list`
- `cais routes` and `cais routes --verbose` (handler names + middleware)
- `cais version` — print framework version
- `cais doctor` — production readiness checks (`ADMIN_TOKEN`, `APP_URL`, CI tooling hints)
- Smoke scaffold test (`scripts/smoke-scaffold.sh`, `generate_smoke_test.go`)
- App-level integration tests: login → dashboard (flash) → logout; contact validation with CSRF (`internal/app/app_test.go`)

#### Config & health

- `validate.Email`, `validate.URL`, `validate.Required`
- `APP_URL` required in production (`cfg.Validate()`)
- DB-aware `/health` endpoint (503 `degraded` when SQLite is down)
- SQLite production defaults (`PRAGMA foreign_keys=ON`, WAL)

### Changed

- Admin auth requires `ADMIN_TOKEN` in production; Bearer header only (no query params)
- Generated resource admin routes use `RequireAuth` by default instead of `AdminAuth`
- Reference app aligned with `cais new` output (routes.go, auth, dashboard, contact validation)
- Blank app scaffold includes `Recover`, `SecurityHeaders`, server timeouts, and `/health`
- Contact scaffold uses `validate.FieldErrors` with name validation
- Auth migration template includes `expires_at` column (7-day default)
- `pwa.FS()` returns `(fs.FS, error)` instead of panicking on failure
- README, AGENTS.md, and `.env.example` synced with all new commands and env vars
- Jobs documentation in README and AGENTS (`cais g job`, `cais jobs work/status`, deploy notes)
- CSP `'unsafe-inline'` tradeoff documented (required for HTMX and inline service-worker script)

### Security

- Removed admin token via query string
- Constant-time admin token comparison
- Rate limiter bucket cleanup for stale entries
- Flash cookies use `HttpOnly` and `Secure` in production

### Fixed

- `cais g auth` migration includes session expiry column on fresh installs
- Local `CAIS_REPLACE` resolves from cwd for remote app directories
- Generated `dashboard_test` scaffold includes `cais` import
- AST route patch preserves `cais.IntParam(...)` lines through gofmt
- CAIS startup banner renders block Unicode logo clearly (no longer reads as "COTS")

### Deprecated

- `middleware.TokenAuth` — use `AdminAuth(cfg)` instead; scheduled for removal in a future release

## [0.4.7] - 2026-07-01

### Added

- Default OG preview and fullscreen PWA (`pkg/cais/meta`, `pkg/cais/pwa`)
- Go on Cais hero image and harbor PNG icon in scaffold assets

### Fixed

- Startup banner redrawn to spell CAIS clearly with block Unicode art

## [0.4.0] - 2026-07-01

### Added

- Interactive console REPL (`cais console`, `pkg/cais/console`) with SQL, history, reload, and typed bindings
- `/logs` development log viewer (`pkg/cais/devlog`, HTMX auto-refresh, localhost only)
- Cais-branded air startup banner (`pkg/cais/boot`)
