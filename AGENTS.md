# Amarra-cais — AI Conventions

Primary reader of this repo is often an LLM agent: cheap `rg`, expensive full reads, file truncation ~2k lines. Optimize for grep-unique names, small modules, and headless tests.

This is the HTML-first fork of Cais. Generated apps use **Amarra Views + Drive**, not Inertia + Svelte. The CLI binary is `amarra-cais` (it does not overwrite `cais`). Cais v0.11.x remains the Inertia product.

## Rule #1: TDD is mandatory

Before writing production code:

1. Write the test in `*_test.go` (framework JS: `pkg/amarra/js/*.test.mjs` or `pkg/cais/js/**/*.test.mjs`)
2. Run: `go test ./... -v -run TestName` (framework JS: `npm run js:test`)
3. Confirm it **fails** for the right reason (missing feature, not a typo)
4. Write the **minimal** code to make it pass
5. Run: `make test` and/or `make js-test` when JS changed
6. Only then refactor

Scaffolded apps: Go tests only (`go test ./...` / `amarra-cais test`). Pages are `web/templates/pages/*.html`, not Svelte.

## Clean Code for Agents (Akita / ranked)

Imperative. Prefer these when trading off effort.

| Priority | Rule                                                                                                                                                                                                  |
| -------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 1        | **Small units** — functions ~4–20 lines; files target 200–300 lines, hard cap ~500 (Go and `pkg/amarra/js/*.mjs`; skip vendor, `*.test.mjs`, `.worktrees`). Split god files before adding more logic. |
| 2        | **SRP** — one reason to change per file/package. Prefer three focused modules over one multi-concern dump.                                                                                            |
| 3        | **Greppable names** — unique domain nouns. Avoid `data`, `handler`, `Manager`, `Service`, `util`, `helper` as primary names. If `rg Name` floods, rename.                                             |
| 4        | **Comments = WHY / provenance** — security tradeoffs, SQLite limits, issue IDs (`#123`), upstream constraints. Never strip intent comments on refactor. No `// increment i` noise.                    |
| 5        | **Explicit contracts** — Go public APIs fully typed; HTML pages and kit tags named; no silent `interface{}`/`any` on boundaries.                                                                      |
| 6        | **DRY** — extract shared logic (generators, handlers, scaffold templates). No copy-variant drift.                                                                                                     |
| 7        | **Headless tests** — one command: `make ci` (or focused `go test ./pkg/... -run X`). SQLite `:memory:`; no manual seed for unit tests. Bug fix → regression test.                                     |
| 8        | **Predictable layout** — table below + generator patch markers. Mirror `foo.go` ↔ `foo_test.go`.                                                                                                      |
| 9        | **Inject deps** — handlers take `Store`, `*view.Renderer`, `cais.Config` via constructor; no hidden globals.                                                                                          |
| 10       | **Early returns** — max ~2 nesting levels for control flow.                                                                                                                                           |
| 11       | **Errors with values** — `fmt.Errorf("tailwind watch: %w", err)` not bare `"failed"`.                                                                                                                 |
| 12       | **Format without debate** — `gofmt` / `make format` (Prettier).                                                                                                                                       |
| 13       | **Structured logs** — JSON request/SQL in dev via `devlog`/`sqllog`; plain text only for CLI UX.                                                                                                      |

### Repo red flags (split when you touch them)

| Path                                          | Notes                                                  |
| --------------------------------------------- | ------------------------------------------------------ |
| `internal/cli/tpl_scaffold_handlers_*.go`     | Split done: home/dashboard/auth + tests + testhelpers  |
| `internal/cli/doctor.go` + `_env` + `_mobile` | Split done: core / env production / mobile checks      |
| `internal/cli/tpl_scaffold_handlers_auth.go`  | ~420 — split login vs signup/reset if it grows further |
| `internal/cli/tpl_scaffold_tooling.go`        | ~600 — CI vs package.json vs Makefile templates        |
| `pkg/amarra/js/drive.mjs`                     | Barrel: visit / html / outlets / response (#406)       |

Scaffold `const tpl*` blobs: one family per file (`tpl_scaffold_handlers_auth.go`), never a mega template dump.

## Structure

| Directory                 | Responsibility                                                                                               |
| ------------------------- | ------------------------------------------------------------------------------------------------------------ |
| `pkg/cais/`               | Framework: config, router, render, middleware, sessions, jobs                                                |
| `pkg/amarra/view/`        | HTML views: `Load`, `<.component>` expand, kit (`form`/`input`/`select`/`textarea`/`checkbox`), `view.Write` |
| `pkg/amarra/`             | Drive/Frame headers (`IsDrive`, `FrameID`)                                                                   |
| `pkg/amarra/stream/`      | Named SSE ops (`append`, `prepend`, `replace`, `morph`, `remove`, `toast`)                                   |
| `pkg/amarra/live/`        | Live WebSocket hub (`Mount`/`Handle`/`Render`, in-process broadcast)                                         |
| `pkg/amarra/js/`          | Drive / Frame / Stream / Hook sources; esbuild → `pkg/cais/pwa/assets/amarra.js`                             |
| `pkg/cais/httpx/`         | Render and redirect helpers for handlers                                                                     |
| `pkg/cais/meta/`          | Open Graph / Twitter preview (`Site`, `PreviewHTML`)                                                         |
| `pkg/cais/session/`       | Cookie sessions (`SignIn`, `SignOut`, `Store`)                                                               |
| `pkg/cais/boot/`          | Rails-style startup banner                                                                                   |
| `pkg/cais/devlog/`        | Development log buffer + `/logs` viewer                                                                      |
| `pkg/cais/sqllog/`        | SQL query logging wrapper (`Wrap`, `EnabledForEnv`, `*Context`)                                              |
| `pkg/cais/console/`       | Interactive REPL (yaegi + SQL)                                                                               |
| `pkg/cais/csrf/`          | CSRF tokens (double-submit cookie)                                                                           |
| `pkg/cais/validate/`      | Form field validation helpers                                                                                |
| `pkg/cais/forms/`         | Template helpers (`csrfField`, `fieldError`, `makeField`, `fieldInput`, `fieldPassword`)                     |
| `pkg/cais/dotenv/`        | `.env` parser (`Parse`, `LoadFile`) used by `cais.Load()`                                                    |
| `pkg/cais/i18n/`          | Locale catalogs (`LOCALE` env, `t` template func)                                                            |
| `pkg/cais/testutil/`      | Test helpers (`NewRenderer`, `NewRequest`, `AssertHTMLContains`, `AssertChatMarkers`)                        |
| `pkg/cais/pwa/`           | Default PWA assets (`InstallForAmarra` ships `amarra.js`)                                                    |
| `pkg/cais/cache/`         | In-memory TTL cache + stable `Key`/`Hash` for ETags                                                          |
| `pkg/cais/pagination/`    | Offset/limit helpers for list pages                                                                          |
| `pkg/cais/fakedata/`      | Sample data for seeds/tests (`Name`, `Title`, `Email`, `Sentence`, `URL`, `Date`, `Seed`)                    |
| `pkg/cais/chat/`          | Chat bubbles, tool UI (`LiveBubble`, `MessageBubble`)                                                        |
| `pkg/cais/middleware/`    | CSRF, sessions, auth, rate limits, security headers                                                          |
| `pkg/cais/passwordreset/` | Password-reset tokens + notifier interface                                                                   |
| `pkg/cais/sqlite/`        | WAL, busy timeout, foreign keys (`Configure`)                                                                |
| `pkg/cais/netutil/`       | Health payload + LAN URLs for mobile testing                                                                 |
| `pkg/cais/migrate/`       | `schema_migrations` runner (idempotent on boot)                                                              |
| `pkg/cais/flash/`         | One-shot flash cookies                                                                                       |
| `pkg/cais/jobs/`          | SQLite background job queue                                                                                  |
| `pkg/cais/jobsui/`        | Localhost `/jobs` dashboard (counts, failed retry/discard, recurring)                                        |
| `pkg/cais/testdata/`      | Fixture HTML (chat_sse partials for framework tests)                                                         |
| `internal/cli/`           | Generators (`amarra-cais new`, `g`, `destroy`) — **HTML + Amarra scaffolds**                                 |
| `cmd/amarra-cais/`        | CLI entry point                                                                                              |
| `cmd/pwagen/`             | Write PWA assets into a target directory                                                                     |
| `website/`                | Starlight docs site (EN + pt-BR) for users — this AGENTS.md stays the agent contract                         |

This repo is **framework + CLI only** (no dogfood app). Apps live outside; create with `amarra-cais new`.

### Generated apps (`amarra-cais new`)

Layout: `web/templates/layouts/app.html` (`#amarra-main`) + `web/templates/pages/*.html` + `web/static/js/amarra.js`. Default scaffold uses `pwa.InstallForAmarra` (no Vite, no gonertia, no HTMX JS bundles).

`amarra-cais g handler` / `amarra-cais g page` generate **HTML** pages in `web/templates/pages/`.

`amarra-cais g resource` generates HTML admin CRUD (`view.Write` + kit `<.form>`). `amarra-cais g stream chat` uses Amarra Stream SSE (`data-amarra-stream`). `amarra-cais g component <kit-name>` seeds the shipped markup of that kit component (so an app restyles the real contract instead of recreating it) and falls back to a generic `{{ .Inner }}` slot for other names; the override file keeps the kit stem (`locale-toggle.html`). `amarra-cais g component --list` prints the overridable components (#63). CI (`TestDocs_viewsAndKitTablesMatchShippedKit`, `TestDocs_amarraJsHookTablesMatchRegister`) fails when the website kit/hook tables drift from those stems and `register()` names (#295).

Handlers do **not** check `HX-Request`. They call `view.Write`.

## Router path params and groups

```go
r.Get("/blog/{slug}", cais.StringParam("slug", blog.Show))
r.Post("/chat/{id}/permissions/{permID}/approve", cais.StringParams("id", "permID", chat.ApprovePermission))
r.Get("/items/{id}/{slug}", cais.IntStringParams("id", "slug", items.Show))
r.Group(middleware.AdminAuth(cfg), func(g *cais.Router) {
  g.Put("/admin/items/{id}", cais.IntParam("id", admin.Update))
  g.Delete("/admin/items/{id}", cais.IntParam("id", admin.Delete))
})
```

**Designed 404** — `r.NotFound(handler)` serves unmatched routes _and_ the param helpers' parse failures (`IntParam`, `StringParam`, `StringParams`). The handler owns the status and runs with the router middlewares (session/flash/CSRF), so it can render a normal page:

```go
r.NotFound(notFound.ServeHTTP)   // notFound calls view.Write(..., Status: http.StatusNotFound)
```

Without it, both paths fall back to `http.NotFound` (text/plain).

**ServeMux conflicts (Go 1.22+)** — registration panics when two patterns under the same method can match the same path and neither is more specific:

```go
// ❌ panic: both match /webhooks/kiwify/delete
r.Post("/webhooks/kiwify/{token}", receiver)
r.Post("/webhooks/{id}/delete", deleteHandler)

// ✅ prefer REST method or a distinct prefix
r.Delete("/webhooks/{id}", deleteHandler)
r.Post("/webhooks/incoming/{token}", receiver)
```

`cais.Router` rewrites the panic with a short hint. `amarra-cais routes` also warns when it can detect this statically from `routes.go`.

## Admin protection

| Mode                    | Middleware                              | Generator flag                   |
| ----------------------- | --------------------------------------- | -------------------------------- |
| Browser admin (default) | `middleware.RequireAdmin("/login", db)` | `amarra-cais g resource` default |
| Bearer token API        | `middleware.AdminAuth(cfg)`             | `--admin-auth bearer`            |

Set `ADMIN_TOKEN` in production (`cfg.Validate()` fails on boot if missing). `AdminAuth` accepts Bearer header only, no query params. No-op in development when unset — but CSRF only exempts a Bearer request whose token matches `ADMIN_TOKEN`, so set it locally when exercising a bearer API, or register `middleware.BearerAPI(prefix, verify)` for a custom token (#364).

Session admin routes require `users.is_admin = 1` (#350); public signup defaults to 0. See `docs/security-upgrade.md` for existing apps and promotion.

`amarra-cais g resource` defaults to session auth (`--admin-auth session`). Use `--admin-auth bearer` for token-only admin APIs without login pages.

**Resource index uses the kit** (#24): the admin index renders `<.filters>` (q on the display field, sort/dir preserved via hidden inputs) + `<.table>` (sortable headers, `?sort=&dir=`, `aria-sort`) + `<.empty>` + `<.pagination base>`; the public index gets `<.filters>`/`<.empty>`/`<.pagination>` too. Generated store methods take `(search, sort, dir string, ...)` — sort is whitelisted per column, search is a LIKE on the display field. Required reference fields seed their parent row in generated tests and `SeedDemo*` (FK constraints). Admin mutations are `POST` create, `PUT` update (`_method=put` on the edit form), `DELETE` destroy (`linkTo` + `method` delete); bulk-delete stays `POST`. Apps generated before this keep POST until regenerated (#269).

## Session auth

`amarra-cais new` includes login/logout, a logged-in `/settings` password change, and protects `/dashboard`. Add to existing apps with `amarra-cais g auth`.

```go
r.Use(middleware.LoadSession(deps.Store.Sessions()))
r.Use(middleware.Flash(cfg))
r.Get("/dashboard", middleware.RequireAuthFunc("/login", dashboard.ServeHTTP))
auth := handlers.NewAuthHandler(views, store, site, store.Sessions(), cfg, catalog)
if err := session.SignIn(w, sessions, r, userID, session.CookieOptionsFromConfig(cfg)); err != nil {
    httpx.ServerError(w, err, cfg)
    return
}
flash.Set(w, "notice", "Bem-vindo!", cfg.CookieSecure())
```

Dev seed user: `demo@example.com` / `password`. Sessions persist in SQLite via `session.NewSQLiteStore`.

**Reset tokens at rest** — `password_reset_tokens.token_hash` stores `passwordreset.Hash(token)` (SHA-256), never the raw bearer value; lookup/consume hash the presented token. Apps generated before this change keep the raw `token` column: invalidate outstanding tokens and migrate (`token TEXT` → `token_hash TEXT`), since a leaked DB/backup/SQL log would otherwise be replayable (#222).

**Session expiry** — cookies and DB rows expire after 7 days (`sessionTTL` / `defaultMaxAge`). SQLite stores `expires_at`; expired rows are ignored on lookup. Prune stale rows with `amarra-cais db prune-sessions` (or call `session.Store.PruneExpired()`).

**Production cookies** — `session.CookieOptionsFromConfig(cfg)` sets `Secure` when `cfg.CookieSecure()` is true (`ENV=production`). The session cookie is then `__Host-cais_session` (Secure, Path=/, no Domain); `TokenFromRequest` still reads a leftover `cais_session` so a deploy rotates without logging everyone out (#395).

## Amarra Views + Drive (default frontend)

Handlers in generated apps render **HTML** via `pkg/amarra/view`. Boot loads templates once (`view.Load`); unknown `<.component>` tags fail at boot, not on the first request.

```go
view.Write(w, r, h.views, view.Page{
  Layout: "app",
  Name:   "dashboard",
  Data: map[string]any{
    "Title":     h.catalog.T("dashboard.title"),
    "Site":      meta.ForRequest(h.site, r),
    "CSRFToken": csrf.TokenFromRequest(r),
    "Flash":     flashMsg,
  },
}, h.cfg)

// Validation — same page, status 422, `.Errors` on inputs
// writeView names the layout: an app with a second layout passes "landing" here (#66).
writeView(w, r, h.views, h.cfg, "app", "dashboard", amarraData(r, h.site, map[string]any{
  "Title":  h.catalog.T("dashboard.title"),
  "Errors": errs,
  "Name":   name,
  "Email":  email,
}), http.StatusUnprocessableEntity)

// Flash on redirect — cais cookie API only
flash.Set(w, "notice", "Saved!", cfg.CookieSecure())
http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
```

Drive requests still render the layout so JS can morph `#amarra-main`. After the morph, `applyHead` copies title, `html lang`, csrf-token, canonical, `hreflang`, description, `og:`/`twitter:` and JSON-LD from the response `<head>` (#403). Frame requests (`Amarra-Frame: <id>`) render `{{ define "frame:<id>" }}` only. A GET 404 whose HTML still has `#amarra-main` morphs and `pushState`s that URL; a 500 with the same marker morphs without pushing (so a refresh does not re-POST). Responses without `#amarra-main` and network failures emit `amarra:drive-error` with a toast — Drive never retries the mutation (#360). A non-HTML response (PDF/DXF/SVG/attachment) to GET is handed to the browser; the same response to a mutation is saved from the fetched body through a blob URL named by `Content-Disposition`, never replayed as GET (#366).

### Template loader contract

`view.Load` globs `web/templates/` once at boot (`pkg/amarra/view/renderer.go`); tests pin it in `pkg/amarra/view/renderer_contract_test.go`:

| Glob                             | Addressable as                 | Notes                                                                                                 |
| -------------------------------- | ------------------------------ | ----------------------------------------------------------------------------------------------------- |
| `layouts/*.html`                 | `view.Page{Layout: "app"}`     | flat; at least one layout is required                                                                 |
| `pages/*.html`, `pages/*/*.html` | `view.Page{Name: "blog/post"}` | name = path under `pages/` minus `.html`; one nesting level, so a blog can keep one file per article  |
| `partials/*.html`                | `{{ template "card" . }}`      | **flat only** — `partials/posts/card.html` never loads; the miss surfaces at render time, not at boot |
| `components/*.html`              | `<.input>` override            | flat only; shipped kit + app overrides keyed by file stem; an unknown `<.x>` fails at boot            |

**Public HTML contract** (`amarra.js`): `data-amarra-skip` (opt out of Drive), `data-amarra-confirm`, `data-amarra-method`, `data-amarra-disable-with`, `data-amarra-frame`, `amarra-click` / `amarra-change` / `amarra-submit` / `amarra-debounce` / `amarra-hook` / `amarra-live`, `<amarra-frame loading="lazy">`. Drive intercepts all same-origin clicks/submits by default — no opt-in attribute exists. Shell nodes outside `#amarra-main` stay stale after a morph; opt in with `<template data-amarra-outlet="id">` (helper `view.Outlet`) or `data-amarra-skip` (#397). GET forms replace the action query with the serialized fields (native GET semantics); persist extra params as hidden inputs, not as leftovers on `action` (#361). A layout with more than one shell marks it on `<body>` (`data-amarra-shell`, the scaffold emits `auth`/`app` from `.Site.LoggedIn`): when the response carries a different value Drive does a full navigation instead of morphing `#amarra-main` (#249). HTMX is not a public dependency. Layout loads a single script: `/static/js/amarra.js`.

```html
{{ define "content" }}
<.form action="/items" method="post">
  <.input name="title" label="Title" value="{{ .Item.Title }}" error="{{ fieldError .Errors "title" }}" />
  <.button type="submit">Save</.button>
</.form>
{{ linkTo "/items/1" "Delete" (dict "method" "delete" "confirm" "Delete this item?") }}
<div amarra-hook="clipboard" data-amarra-copy="hi">Copy</div>
<.input type="password" name="password" />
<button type="button" amarra-hook="password" data-amarra-password-for="#password"
        data-amarra-label-show="Show password" data-amarra-label-hide="Hide password">Show</button>
<select amarra-hook="reveal" data-amarra-reveal-show="access_keys" data-amarra-reveal-target="#aws-keys">
  <option value="default_chain">Default chain</option>
  <option value="access_keys">Access keys</option>
</select>
<div id="aws-keys" hidden>…keys…</div>
<button type="button" amarra-hook="theme"
        data-amarra-theme-key="app-theme"
        data-amarra-theme-color="#f5f5f4" data-amarra-theme-color-off="#0f172a"
        data-amarra-theme-on-label="Dark mode" data-amarra-theme-off-label="Light mode">Light mode</button>
{{ end }}
```

Shipped `amarra-hook` builtins: `bulk` (select-all on the current page: container `amarra-hook="bulk"` with `input[data-amarra-bulk-all]` + row checkboxes `input[data-amarra-bulk-row]`; header shows `indeterminate` when some rows are selected; optional `[data-amarra-bulk-bar]` appears when count > 0 with `[data-amarra-bulk-count]` as the label; the action itself stays a Drive POST/DELETE of the selected ids), `clipboard`, `dialog` (native `<dialog>`: container `amarra-hook="dialog"` with `a|button[data-amarra-dialog-open]` + `dialog[data-amarra-dialog-target]`; `showModal()` gives Esc, focus trap and `::backdrop`; `aria-modal="true"` set on connect; focus returns to the opener on close; optional `button[data-amarra-dialog-close]`; opener `href` / `data-amarra-dialog-src` copies onto the inner `<amarra-frame>` so `Amarra-Frame` loads the fragment and Drive does not morph `#amarra-main` (#392); `<.modal>` renders the dialog target), `dropdown` (row actions / overflow menus: container `amarra-hook="dropdown"` with `button[data-amarra-dropdown-button aria-expanded]` + `div[data-amarra-dropdown-menu hidden]`; click toggles, Esc and outside clicks close, menu-item clicks close after acting), `nav` (re-sync active link after Drive morph: set `amarra-hook="nav"` + `data-amarra-nav-on` / `data-amarra-nav-off` class lists on the nav container; matches `a.pathname === location.pathname`, ignores query, sets `aria-current="page"`, runs on connect / `amarra:morphed` / `popstate`), `password` (toggle `type` + `aria-pressed`; falls back to the closest sibling `input` when `data-amarra-password-for` is missing, swaps `aria-label` via `data-amarra-label-show`/`data-amarra-label-hide`, icons accept `data-amarra-password-icon` with `data-cais-password-icon` as legacy alias), `reveal` (show/hide a target when the control value matches, no Drive round-trip), `sidebar` (drawer toggle: `amarra-hook="sidebar"` on the button with `data-amarra-sidebar-target="#amarra-nav"`; sets `data-amarra-sidebar-open` on the panel, `aria-expanded`, Esc and outside-click close), `select` (search-by-default combobox: the native `<select>` stays in the DOM for value/`required`/iOS but is clipped, and a trigger + filtered listbox is injected, writing the choice back and firing `change`; kit `<.select>` / `fieldSelect` emit `amarra-hook="select"` and bare `<select>` is auto-enhanced, while an explicit `amarra-hook` (e.g. `reveal`) keeps it native; coarse pointers keep the OS picker; opt out with `data-amarra-select-search="false"`, search placeholder via `data-amarra-select-search-placeholder`), `theme` (toggle `html.light`, persist `localStorage["amarra-theme"]`, optional `theme-color` meta), `tour` (data-attribute walkthrough: container `amarra-hook="tour"` with `[data-amarra-tour-start]` + N x `[data-amarra-tour-step]`, each carrying `data-amarra-tour-title` / `data-amarra-tour-text`; walks steps in DOM order skipping invisible ones, injects the overlay + spotlight + balloon (Anterior / Próximo → Concluir / pular / `n / total`), repositions on scroll/resize via rAF and drives with `→`/`Enter`, `←`, `Esc`; focus returns to the start button, #322). The theme hook is configurable per element (#30): `data-amarra-theme-key` (storage key, default `amarra-theme`), `data-amarra-theme-class` (default `light`), `data-amarra-theme-color` / `data-amarra-theme-color-off` (`theme-color` meta hex), `data-amarra-theme-on-label` / `data-amarra-theme-off-label` (swap button text; keeps `aria-pressed`). The scaffold ships the toggle in the sidebar (`layout.theme_light`/`layout.theme_dark`) and keeps the palette in CSS variables (`input.css`: `:root` = dark harbor, `html.light` = light) that `tailwind.config.js` reads through `rgb(var(--amarra-*) / <alpha-value>)` — so `html.light` flips every `bg-ink`/`text-foam`/`border-copper` class without restyling the kit (#258). If you set a custom key, copy it into the FOUC snippet below so restore matches. Put this FOUC snippet in the layout `<head>` before CSS so a stored light theme does not flash dark:

```html
<script nonce="{{ .CSPNonce }}">
  try {
    if (localStorage.getItem("amarra-theme") === "light")
      document.documentElement.classList.add("light");
  } catch (e) {}
</script>
```

Shipped kit (override in `web/templates/components/`): `form`, `input`, `password` (input + eye toggle overlaid inside the field via `cais-password-wrap`, wired to `amarra-hook="password"`, supports `name`/`label`/`value`/`error`/`autocomplete`/`required`), `select` (native `<select>`; progressive `appearance: base-select` in scaffold `input.css`; `:user-invalid` coexists with Go `.Error`), `textarea`, `checkbox`, `button`, `flash`, `nav`, `pagination`, `modal`, `locale-toggle` (one `POST /locale` button per `locales=` / page `.Locales`, default `en,pt`; `data-amarra-skip`; `links="pt:/x,en:/en/y"` emits `<a hreflang data-amarra-skip>` for path-prefix i18n, #400), `stat` (KPI card: `label`/`value` + optional `delta`/`hint`/`href`), `empty` (empty state: `title`, body slot, optional `href`/`action` link), `table` (rows in the `.Inner` slot; `cols` from page data — `Field`/`Label`/`Sortable` maps — plus `sort`/`dir` for server-side sort links (`?sort=&dir=`, toggles dir, `aria-sort`), optional `frame` so only the table morphs), `filters` (GET form: `action`, optional `frame`/`submit`/`clear` href, fields in the `.Inner` slot become query params — hidden inputs preserve `sort`/`page`), `accordion` (visual group for `<.collapse>`), `collapse` (`<details>`/`<summary>`: `title`, optional boolean `open`, optional `name` for exclusive groups), `tabs` / `tab` (exclusive `<details name>`; default name `tabs`; `open` from server HTML after Drive morph), `switch` (bool checkbox: `name`/`label`, boolean `checked`; resource generators stay on `<.checkbox>`), `drawer` (side `<dialog>` with `data-amarra-dialog-target`; same `amarra-hook="dialog"` as `<.modal>`; opener + drawer share that container), `tooltip` (`text` plus trigger slot; hover and `focus-within`; not for required form copy). Boolean kit flags (`open`) are `open="true"`. One slot: `.Inner`. Self-closing `<.flash />` is allowed. `<.form>` injects `csrf_token` from `.CSRFToken` and passes extra HTML attrs through to the `<form>` (`data-amarra-skip`, `class`, `id`, `target`, `novalidate`) (#301). File uploads: `<.input type="file" accept="image/*" />` inside `<.form enctype="multipart/form-data">` (do not set `value` on file inputs).

`{{ linkTo "/x" "Label" }}` emits a plain `<a>` — Drive intercepts it by default. Optional `(dict "method" "delete" "confirm" "Sure?" "frame" "cart" "skip" true "disable-with" "…")`. `skip: true` emits `data-amarra-skip` (#398).

**Kit CSS** — the scaffold's `tailwind.config.js` scans `./web/templates/**/*.html`, `./web/static/css/kit-classes.txt`, plus the module's `pkg/amarra/view/components/**/*.html` (resolved with `go list -m`). The kit HTML never lives in the app; `kit-classes.txt` is the fallback when `go list -m` fails (PaaS CSS before `go: downloading`, #391). `shippedKitContent()` warns on that failure. Dropping both entries prunes kit-only utilities and `<.input>`/`<.button>`/`<.flash />` render unstyled (#372).

**Kit attributes interpolate** like plain markup: `<.stat label="Potência" value="{{ .Power }} kWp" />` renders `5 kWp`, and a value may mix text with several actions (a bare `{{ .X }}` keeps the raw expression, so non-string data still works in the component's `if`/`range`). A control action (`{{ if }}`/`{{ range }}`) in an attribute value fails at boot instead of printing `{{ … }}` to the user (#72). Optional tag attrs (`class`, `click`, `enctype`, `accept`, …) are empty `$vars` when omitted so a kit tag inside `{{ range }}` does not 500 on the row (#43, #302); `<.flash />` and pagination still read page data.

**Live** (`GET /amarra/live`) is an opt-in WebSocket hub. CRUD stays on Drive. Register views with `hub.Register`; pages use `amarra-live` + `amarra-click`. CSRF is the join payload vs the handshake cookie. Hub is in-process only, so Live is **single-replica**: two app replicas do not share sockets (cross-replica fan-out needs an external bus). Slow-client drops are counted by `hub.Dropped()` and logged (first drop, then every 100); after the inbox drains, the connection sends one `resync` with the current `Render()` and `Lost`, and the client emits `amarra:live-resync` so the view converges instead of staying stale (#376). The client reconnects with bounded exponential backoff + jitter, resets the attempt count on `open`, treats 1003/1008/1011 as permanent (`data-amarra-live-state="failed"` + `amarra:live-state`), cancels when the root leaves the document, and never opens two sockets for one root (#375). `sock.Patch`, `sock.Stream`, and `sock.Push` ride on the morph message.

**Stream HTTP:** `stream.WriteHTTP(w, stream.Op{Kind: "append", Target: "list", HTML: row})` with `Content-Type: text/vnd.amarra-stream` applies ops instead of morphing `#amarra-main`.

**Frontend TDD** — framework JS unit tests plus a small Playwright suite against a generated scaffold (#294):

```bash
npm run js:test   # pkg/cais/js/**/*.test.mjs + pkg/amarra/js/**/*.test.mjs
make e2e          # scripts/e2e-scaffold.sh: amarra-cais new + Drive/login/dialog/live/stream/SW
```

## New page (scaffolded app)

1. Go test in `internal/handlers/foo_test.go` — `setupTestViews(t)` + assert HTML (`id="amarra-main"`, form fields)
2. HTML page in `web/templates/pages/foo.html` (`{{ define "content" }}`)
3. Handler — `view.Write` / `writeView` with `amarraData`
4. Register the route in `internal/app/routes.go`

Or use `amarra-cais g handler foo` (creates handler + test + `web/templates/pages/foo.html` + route patch).

Pass `meta.SiteFrom(appName, cfg.AppURL)` from bootstrap for OG/Twitter in page data (`amarraData` / `meta.ForRequest`).

**Integration tests** (`internal/app/` when present, or handler tests): GET page first; POSTs return `303` on success and `422` HTML with `.Errors` on validation. Do not set `X-Inertia`.

## CSRF

- `middleware.CSRF(cfg)` on the router (validates POST/PUT/DELETE/PATCH)
- Double-submit cookie (`cais_csrf`) — token in cookie + form field or `X-CSRF-Token` header; no server-side token store
- Skip set (`skipCSRF`): `/health`, `/static/`, the crawler files `/sitemap.xml`, `/robots.txt`, `/llms.txt`, and machine clients whose Bearer token matches `ADMIN_TOKEN` (or a `BearerAPI(prefix, verify)` registration). The token is validated before any content-type check, so `curl -d` clients work and an unvalidated header on a form still gets the double-submit check. The crawler GETs must go out **without `Set-Cookie`**, or Search Console answers "Não foi possível buscar o sitemap" (#342). `/api/` alone is not exempt: a session route under it keeps the double-submit check, and an invalid Bearer never falls back to the session cookie (#364). Closed set for crawler files: an app's own `.xml` route may be authenticated, so never widen it to an extension match.

**Static files** — `StaticForEnv` registers via `handlePattern`, not `wrap()`, so `/static` never gets session/flash. Development is `no-store`. Production 200s for fonts/icons/images are `public, max-age=31536000`; CSS, JS, the web manifest, and `sw.js` are `public, max-age=0, must-revalidate` because those URLs stay the same across deploys (#359). Do not send the year-long TTL on 404s. HTML from `view.Write` stays `no-store` (#80, #355). The service worker network-first fetch for `/static/js/` (framework + app JS) and `/static/css/` uses `cache: "no-cache"` so the HTTP cache cannot keep last year's bytes. Icons, images, and the manifest stay cache-first and still need `amarra-cais pwa --bump` (#399).

**HTML templates** — pass `meta.ForRequest(site, r)` / `amarraData`; layout renders `<meta name="csrf-token">` + `amarra.js` sends `X-CSRF-Token` on Drive requests. Forms: `{{ csrfField .CSRFToken }}` or hidden `csrf_token` input. Kit `<.form>` injects the CSRF field itself from the root data (`$.CSRFToken`) — do not duplicate it inside the slot.

**Integration tests** — GET page first (read `csrf` cookie), then POST with matching `csrf_token` field + cookie.

## Flash messages

- `middleware.Flash(cfg)` on the router (after `LoadSession`)
- **One API:** `flash.Set(w, "notice", "Saved!", cfg.CookieSecure())` then redirect.
- Read on the next request: `flash.MessageFromRequest(r)` → put into page data (scaffold `amarraData` copies `s.Flash`). Layout: `<.flash />` **inside** `#amarra-main` so Drive morph keeps notices.
- Helpers: `{{ flashMessage .Flash }}` (`pkg/cais/forms`) — never `{{ .Flash }}` (stringifies the struct)
- One-shot: consumed on the next request

## Mobile PWA

- `boot.Print` shows **LAN** URLs for phone testing on Wi‑Fi
- `GET /health` returns `lan_urls` via `netutil.HealthPayload` — use this array, never concatenate `APP_URL` + port manually
- `amarra-cais pwa --bump` increments `CACHE_VERSION` in `sw.js` after template/HTML changes
- `amarra-cais dev` auto-bumps `CACHE_VERSION` when `sw.js` exists (fresh assets on phone without a manual bump)
- `amarra-cais doctor --mobile` checks flash markup, Google Fonts CSP, `amarra.js`, SW cache (network-first `/static/js/`), chat form CSS, `#chat-messages` scroll container, and health `lan_urls`. `doctor` (and `--mobile`) also warns when `web/static/fonts/*.{woff2,woff,ttf,otf}` exceeds 200 KiB — subset, do not preload the full variable file (#356).
- Scaffold ships the docs-site heading font: `layouts/app.html` links Fraunces and the generated `.env` allows `CSP_STYLE_SRC=https://fonts.googleapis.com` + `CSP_FONT_SRC=https://fonts.gstatic.com`. Without those env vars the default CSP blocks the font and headings fall back to the system serifs; drop the `<link>` (and the env lines) if the app must stay strict-CSP/offline-first
- Brand assets: scaffolds ship a **neutral placeholder** tile (`pkg/cais/pwa/assets/icon.png`, 512×512) plus a generated `icons/icon-512-maskable.png`; the manifest splits `any` (192 + 512) from `maskable`. `amarra-cais doctor` warns while `web/static/icons/*`, `og.png`, `favicon.svg` and the welcome `img/go-on-cais.jpg` are still the placeholders (#64, #382). `new` writes the welcome JPG once; `amarra-cais pwa` refreshes runtime assets only and does not recreate it after the app deletes it (#382).
- Custom SW rules: never edit `web/static/js/sw.js` (generated). Keep app rules in `web/sw.custom.js`; `SyncServiceWorker` injects it at the template's `// amarra:sw-custom` marker on every `amarra-cais pwa`/`upgrade`, and `self.amarraSwFetchBefore(event, request, url) === true` bypasses framework fetch handling (#421).

**Mobile checklist:** `amarra-cais doctor --mobile` → `amarra-cais pwa --bump` → open boot **LAN** URL on phone → stay on the page while SSE streams (Drive morphs `#amarra-main`; a full navigation drops the EventSource)

## Security headers

- `middleware.SecurityHeaders(cfg)` on the router (after `Recover`)
- Sets `X-Content-Type-Options`, `X-Frame-Options`, `Referrer-Policy`, `Permissions-Policy`
- Default `Permissions-Policy` is `camera=(), microphone=(), geolocation=()` in every env; `img-src` is `'self' data:` unless `CSP_IMG_SRC` is set (#262). A scanner app sets `PERMISSIONS_POLICY=camera=(self), microphone=(), geolocation=()` and a remote image CDN via `CSP_IMG_SRC=https://images.example.com`
- `frame-src` is `'self'`; third-party embeds (video room, map, player) opt in with space-separated hosts in `CSP_FRAME_SRC` (#379). `frame-ancestors 'none'` and `X-Frame-Options: DENY` stay fixed — the app is not embeddable by other sites
- CSP `script-src` is `'self'` plus a per-request nonce (`view.Write` injects `.CSPNonce` into `map[string]any` page data). Stamp `nonce="{{ .CSPNonce }}"` on every inline `<script>` (FOUC snippet, SW register). Apps that still need unsigned inline scripts set `CSP_SCRIPT_SRC='unsafe-inline'` (#263)
- Adds `Strict-Transport-Security` in production (`ENV=production`)
- CSRF and flash cookies use `Secure` when `cfg.CookieSecure()` is true
- Session rotates on login (invalidates previous token)

## Rate limiting

Wrap sensitive POST routes with per-IP token buckets:

```go
loginLimit := middleware.NewRateLimiter(10, cfg) // 10 req/min
resetLimit := middleware.NewRateLimiter(10, cfg) // 10 req/min
r.Post("/login", loginLimit.Middleware(http.HandlerFunc(auth.LoginPost)).ServeHTTP)
r.Post("/forgot-password", resetLimit.Middleware(http.HandlerFunc(auth.ForgotPasswordPost)).ServeHTTP)
```

Rate limiters use `middleware.ClientIP(r, cfg)` — set `TRUSTED_PROXIES` when behind a reverse proxy.

## SSE / streaming

Amarra Stream (`pkg/amarra/stream`) is the named-op contract. Long-lived streams need server and handler setup:

| Setting        | Normal handlers | SSE routes                                             |
| -------------- | --------------- | ------------------------------------------------------ |
| `WriteTimeout` | `30s` ok        | **`0`** (disabled) — set on chat/stream routes         |
| Flush          | N/A             | `stream.Flush(w)` — never assert `http.Flusher` on `w` |

```go
import (
    "github.com/puppe1990/amarra-cais/pkg/amarra/stream"
    "github.com/puppe1990/amarra-cais/pkg/cais/chat"
)

func streamHandler(w http.ResponseWriter, r *http.Request) {
    stream.RelaySSE(w)
    _ = stream.WriteOp(w, stream.Op{Kind: "morph", Target: "chat-live", HTML: chat.LiveBubble("token…")})
    _ = stream.WriteOp(w, stream.Op{Kind: "append", Target: "chat-history", HTML: chat.MessageBubble(chat.RoleAssistant, "done", time.Now().UTC())})
    _ = stream.Flush(w) // never w.(http.Flusher) — middleware may hide Flusher
}
```

Named ops: `append`, `prepend`, `replace`, `morph`, `remove`, `toast`. Chat partials use `data-amarra-stream` (not `hx-ext` / `sse-ext`).

**Chat template patterns** — two partials ship with `amarra-cais g stream chat`:

| Partial               | Use case                        | DOM                                                                    |
| --------------------- | ------------------------------- | ---------------------------------------------------------------------- |
| `chat_sse.html`       | Echo / simple bots              | `#chat-history` + `#chat-live`; `data-amarra-stream`                   |
| `chat_sse_agent.html` | Agent streaming (tokens, tools) | `#chat-history` + `#chat-stream` + `#chat-live` under `#chat-messages` |

**Server helpers** — `pkg/cais/chat`: `LiveBubble`, `MessageBubble`, `SafeMessageBubble`, `ToolCallBubble`, `ToolResultBubble`, `DetailBubble`, `Truncate`, `SelectWindowWithLastUser`, `UnsafeLiveHTML` / `UnsafeMessageHTML` (caller sanitizes HTML).

**Chat handler tests** — `amarra-cais g stream chat` generates handler tests using `testutil.AssertChatMarkers` (Show) and `testutil.AssertHTMLContains` (PostMessage bubble). Missing records return `http.NotFound` (not 500):

```go
conv, err := h.store.FindConversationByID(id)
if err != nil {
    http.NotFound(w, r)
    return
}
```

## Drive / Frame / Hook

Used by `amarra-cais new` / `g resource` / `g stream chat`.

- Pages in `web/templates/pages/` — `{{ define "content" }}` plus optional `{{ define "frame:<id>" }}`
- Layout: `#amarra-nav`, `#amarra-main`, `#amarra-toast-host`; one script `/static/js/amarra.js`
- Do not test with `HX-Request`. Drive sets `Amarra-Drive: true`; frames set `Amarra-Frame: <id>`
- List caching — combine `cache.Key(...)` + `cache.Hash(version)` with `httpx.NotModified` / `httpx.SetETag` for 304 responses on stable list pages

`httpx.WritePage` renders the current page contract. Generators must not emit `hx-*`.

## Form validation

Use `validate.Email`, `validate.URL`, `validate.Required`, `validate.MinLength`, `validate.MaxLength` for single-field checks. For multiple fields, collect errors in `validate.FieldErrors`:

```go
var errs validate.FieldErrors
if item.Name == "" {
  errs.Add("name", "Name is required")
}
if errs.Any() {
  // re-render form with errs map — templates use {{ fieldError .Errors "name" }}
}
```

Pass `errs` as `.Errors` in page data when re-rendering forms.

The default renderer does not register `formatMoney` (#265). An app that needs currency formatting adds a local template func.

**Form helpers** (`pkg/cais/forms`, registered on the view renderer):

```html
{{ fieldInput (makeField "name" "Name" .Name "text" true .Errors) }}
```

`makeField` returns `forms.FieldData`; `fieldInput` renders input/textarea/checkbox + error. Resource generator admin forms use these plus kit `<.form>` / `<.button>`.

Password fields: always `fieldPassword` (eye show/hide).

Foreign-key selects:

```html
{{ fieldSelect (makeSelectField "category_id" "Category" .Item.CategoryID .CategoryOptions true
.Errors) }}
```

## Foreign keys in generators

`amarra-cais g resource post --fields title:string,category_id:references` (or `category:belongs_to`):

- Migration column: `INTEGER [NOT NULL] REFERENCES categories(id)`
- Store: `ListCategoryOptions()` — `SELECT id, COALESCE(name, title, id) FROM categories`
- Admin form: `fieldSelect` / `makeSelectField` populated from options

Generate the parent resource first (`amarra-cais g resource category --fields name:string`). Referenced table needs a `name` or `title` column for labels.

## Integration tests (auth flows)

Multi-step flows belong in `internal/app/` (full router + CSRF + session + HTML) when you add them; scaffold ships focused handler tests:

1. `GET /login` (or `/signup`) — read `csrf` cookie
2. `POST` with matching `csrf_token` field + cookie
3. Follow session/flash cookies on subsequent requests

Success: `303`. Validation: `422` HTML containing the field error. Handler tests use `setupTestViews` + `httptest` (see generated `home_test.go` / `auth_test.go`).

## New table

1. Store test with `":memory:"` before the migration
2. SQL in `internal/store/migrations/NNN_name.sql`
3. Methods on the `store.Store` interface
4. Wrap DB with `sqllog.Wrap` in `NewSQLiteStore` for development query logs (`Exec`/`Query`/`QueryRow` plus `*Context`; short methods use `context.Background()`, #264)
5. Migrations tracked in `schema_migrations` via `pkg/cais/migrate` (idempotent on boot)

**SQLite concurrency (SSE / chat)** — scaffold `NewSQLiteStore` calls `sqlite.Configure`: `journal_mode=WAL`, `busy_timeout=5000`, `foreign_keys=ON`, `MaxOpenConns(1)`. WAL allows concurrent readers while a writer holds the lock briefly; `busy_timeout` retries instead of immediate `SQLITE_BUSY`. SSE handlers poll the DB in a loop — keep writes short and avoid long transactions during streams. For heavy write concurrency, consider a dedicated writer queue.

**Migration down sections** — use `-- up` / `-- down` markers in `.sql` files (generator default for resources):

```sql
-- up
CREATE TABLE bookmarks (...);

-- down
DROP TABLE IF EXISTS bookmarks;
```

`amarra-cais db rollback` executes the `-- down` SQL, then removes the `schema_migrations` row. Without a down section it refuses (the schema would stay behind and the next apply would collide); `--allow-record-only` keeps the old record-only behavior (#374).

## Development logging

In `ENV=development`:

- `middleware.LoggerTo(devlog.MirrorDefault(...))` — JSON request logs when `cfg.LogJSON()` (`kind: request`); `LOG_FORMAT=text` opts out
- `sqllog.ConfigForEnv(env)` — SQL JSON logs in development (`kind: sql`); plain text when `JSON: false`. `sqllog.DB`/`Tx` log `ExecContext`/`QueryContext`/`QueryRowContext`; short methods delegate to `context.Background()`. Generated stores may keep the short methods (#264).
- `devlog.Register(r, cfg.Env, buf)` — mounts `/logs` (direct loopback only; forwarding headers are rejected, #365)
- `jobsui.Register(r, db)` — mounts `/jobs` (direct loopback only, all envs; SSH tunnel in production)

Boot banner via `boot.Print` in `cmd/server/main.go`. Port auto-pick via `cais.ResolvePort` when preferred port is busy.

Set `APP_URL` for absolute OG image URLs. **`APP_URL` and `PORT` are required when `ENV=production`** — `cfg.Validate()` fails on boot if missing. `PORT=4096` (12-factor number) is canonicalized to `:4096` (#303). Explicit invalid values (`MAX_BODY_BYTES`, `PORT` shape, `APP_URL` shape, `TRUSTED_PROXIES`, CSP extras with a line break) also fail Validate; other missing variables still use their defaults (#286).

Set `TRUSTED_PROXIES` (comma-separated IPs) when behind a reverse proxy so `middleware.ClientIP` trusts `X-Forwarded-For` for rate limiting and logging.

`cais.Load()` applies a local `.env` if present (`pkg/cais/dotenv.LoadFile`). Keys already in the process env win — `t.Setenv`, systemd `Environment=`, and CI secrets are not overwritten. Missing `.env` is a no-op.

Set `LOCALE=en` (default) or `LOCALE=pt` for UI strings via `pkg/cais/i18n`. Kit `<.locale-toggle locales="en,pt,es">` (or page `.Locales`) adds extra catalog buttons; default is `en,pt` (#300). Path-prefix i18n (`/en/...`) uses `i18n.PathLocale` before `LocaleMiddleware` and `<.locale-toggle links="pt:/x,en:/en/y">` (#400). See [i18n design](docs/superpowers/specs/2026-07-01-i18n-design.md).

Per-request locale is wired: `i18n.LocaleMiddleware` resolves `?lang=` / the `cais_locale` cookie, `view.Load(fsys, bootCatalog, enCatalog, ptCatalog…)` parses one page set per catalog and `view.Write` picks it from the request, and handlers translate Go-side copy with `i18n.CatalogOr(r, h.catalog).T(...)` (`h.t(r, ...)` in the scaffold). Do not capture a catalog at boot for request copy — the language toggle would silently do nothing (#211).

## Dev reload (`amarra-cais dev`)

Editing HTML/CSS must not cost a rebuild (#340). In `ENV=development` the scaffold:

- loads templates from `web/templates` (or `TEMPLATES_DIR`) with `os.DirFS`; production keeps the `//go:embed` copy (`templateFS` in `internal/cli/tpl_scaffold_main.go`)
- runs `devreload.Watch` (`pkg/cais/devreload`): a poll watcher (`400ms`, `150ms` settle) over the templates dir + built `styles.css` calls `view.Renderer.ReloadFromDir` on a `.html` change — a full re-parse (kit `ExpandAll` + every locale set, #211) swapped under `mu.Lock`; a parse error logs and keeps the previous set
- pings open tabs over `GET /_dev/reload` (dev-only, direct loopback only; forwarding headers are rejected, #365, `devreload.Hub`); the layout's dev script reloads the tab, and a changed `boot` id means air restarted the process for a `.go` edit
- keeps air for `.go` only: `include_ext = ["go"]` and `web` in `exclude_dir`, or the Tailwind write would rebuild the process

`app.Deps.DevReload` is nil in production, so the route is not mounted. Tests: `pkg/cais/devreload`, `pkg/amarra/view/renderer_reload_test.go`, `internal/cli/tpl_scaffold_devreload_test.go`, e2e `e2e/dev-reload.spec.mjs`.

## CLI generators

```bash
amarra-cais new myapp              # includes AGENTS.md, GitHub Actions CI, pre-commit, golangci-lint, Prettier
amarra-cais new myapp --minimal
amarra-cais new myapp --blank
amarra-cais new myapp --module github.com/acme/myapp
amarra-cais g [--dry-run] stream chat              # SSE chat: conversations, messages, stream relay scaffold
amarra-cais g [--dry-run] resource bookmark --fields title:string,url:url,notes:text? --public --paginate --force
amarra-cais destroy [--dry-run] resource bookmark   # undo generator output
amarra-cais destroy [--dry-run] model bookmark      # remove model + migration + store methods
amarra-cais destroy [--dry-run] handler settings
amarra-cais destroy [--dry-run] auth                # remove login/auth scaffolding
amarra-cais destroy [--dry-run] migration add_tags  # remove *_add_tags.sql
amarra-cais g [--dry-run] model bookmark --fields title:string,url:url
amarra-cais g [--dry-run] handler settings
amarra-cais g [--dry-run] page about
amarra-cais g [--dry-run] component card
amarra-cais g component --list       # kit components an app can override
amarra-cais g [--dry-run] migration add_tags
amarra-cais g [--dry-run] auth       # login/logout + /settings password change + protected dashboard
amarra-cais g [--dry-run] console    # scaffold cmd/console/main.go
amarra-cais g [--dry-run] ci         # add CI/pre-commit to existing apps
amarra-cais g [--dry-run] job send_welcome --cron "0 3 * * *"
amarra-cais doctor [--mobile]        # verify amarra.js, layouts/app.html, air, go.mod, PWA/mobile
amarra-cais pwa [--bump] [--force]   # refresh PWA assets; --bump cache, --force resets brand
amarra-cais upgrade [version] [--dry-run]  # bump framework, run doctor, print migration steps
amarra-cais link [path] [--unlink]   # go.mod replace for local framework dev (do not commit; unlink before push)
amarra-cais routes                   # list routes from internal/app/routes.go
```

**Aliases:** `amarra-cais g` → generate, `amarra-cais i` → install, `amarra-cais b` → build, `amarra-cais s` → server, `amarra-cais c` → console.

Field types: `string`, `text`, `url`, `bool`, `int`, `date`, `references` (or `name:belongs_to`). Suffix `?` for optional.

**Resource options:** `--public` (public list page — read-only; bool fields are not toggled from that page, #261), `--paginate` (admin index pagination, 25/page), `--no-seed` (skip demo data), `--admin-auth session|bearer` (default: session).

**Model generator** — `amarra-cais g model` creates model struct, migration, and store methods only (no handlers, templates, or routes). Use for data layer without admin CRUD.

**Dry-run** — `amarra-cais g --dry-run ...` and `amarra-cais destroy --dry-run ...` print planned changes without writing files.

**Destroy** — `amarra-cais destroy resource|handler|model <name>` removes generated files and unpatches `routes.go`, `store.go`, `seeds.go`, and layout nav where applicable. `destroy model` also drops the model's store methods/interface entries, its sort helper, its `RunSeeds` insert and its `store_test.go` tests — and refuses, naming the caller, while another file still calls them (`internal/handlers/bookmarks.go still calls ListBookmarks — run: amarra-cais destroy handler bookmarks`; an `admin_*` caller gets a `--force` hint instead, since no destroy command owns that file) (#245). `destroy handler` and `destroy auth` also prune the route statements they own plus the limiter declarations and imports only those routes used, so the app still compiles right after (#248), and a destroy that empties `internal/store/migrations/` writes the scaffold's `001_init.sql` placeholder back — `//go:embed migrations/*.sql` needs at least one match (#254). `destroy auth` also reverts `app.go` session middleware. `destroy migration` removes matching `*_<name>.sql` only (does not roll back `schema_migrations`).

**Demo seed** — `amarra-cais g resource` (unless `--no-seed`) generates `SeedDemo*` store methods and wires them into `cmd/server/main.go` at boot.

## App commands (run from an Amarra app)

```bash
amarra-cais install  # npm install + go mod tidy
amarra-cais css      # build Tailwind
amarra-cais dev      # templates/CSS reload in-process + tailwind watch + air for .go (#340)
amarra-cais build    # bin/server
amarra-cais server   # go run ./cmd/server
amarra-cais test     # go test ./...
amarra-cais doctor [--mobile]  # verify amarra.js, air, go.mod, PWA/mobile
amarra-cais pwa [--bump] [--force]  # refresh PWA assets; preserves brand unless --force
amarra-cais upgrade [version]  # bump the framework in go.mod + migration checklist
amarra-cais console  # Rails-style REPL (store, cfg, db + sql)
amarra-cais routes   # list HTTP routes from internal/app/routes.go
amarra-cais link [../amarra-cais] [--unlink]  # go.mod replace for local framework dev (unlink before push)
amarra-cais db migrate        # run pending migrations
amarra-cais db status         # list applied/pending migrations
amarra-cais db rollback       # roll back last migration (requires -- down; --allow-record-only opts out)
amarra-cais db prune-sessions # delete expired login sessions from SQLite
amarra-cais db seed           # run internal/db/seeds.go (idempotent; safe in production for catalog data)
amarra-cais db seed --list    # list seed helpers referenced in seeds.go
amarra-cais jobs work [--queues default,mail] [--concurrency 2]
amarra-cais jobs status
amarra-cais routes --verbose  # routes with handler names and middleware
amarra-cais version           # print framework version
```

## Background jobs

SQLite queue in `pkg/cais/jobs` (same DB file as the app). See [jobs design](docs/superpowers/specs/2026-07-01-jobs-design.md).

**Dashboard:** `GET /jobs` (localhost only, all envs) via `jobsui.Register` in `app.New`. Detail: `GET /jobs/{id}`. Filter `?kind=`. Failed: Retry / Discard. Orphans: Requeue stuck (skips live worker jobs). Finished: Clear finished. Worker heartbeats show liveness; two live workers warn (one SQLite file). `amarra-cais routes` lists these when `jobsui.Register` is present.

```bash
amarra-cais g job prune_sessions --cron "0 3 * * *"  # internal/jobs/*.go + registry + cmd/worker
amarra-cais db migrate                                # jobs + recurring_tasks tables
amarra-cais jobs work --concurrency 2                   # worker + delayed-job dispatcher + heartbeat
amarra-cais jobs status                               # counts + queues + workers + recurring
amarra-cais jobs retry 12
amarra-cais jobs discard 12
amarra-cais jobs prune [--older 24h]
```

Enqueue from handlers:

```go
jobs.Enqueue(ctx, jobStore, jobs.Options{Kind: "SendWelcome", Payload: data})
```

Inspect / recover:

```go
store.List(ctx, jobs.ListFilter{Status: jobs.StatusFailed, Kind: "SendWelcome"})
store.RetryFailed(ctx, id)
store.Discard(ctx, id)
store.PruneFinished(ctx, 24*time.Hour) // 0 = all finished rows
store.RequeueOrphaned(ctx, jobs.DefaultWorkerStale)
store.ListLiveWorkers(ctx, jobs.DefaultWorkerStale)
```

Register handlers in `internal/jobs/registry.go`. Built-in: `PruneSessions`. Production: run `amarra-cais jobs work` as a separate process next to `bin/server`. Open `http://127.0.0.1:<port>/jobs` (SSH tunnel if remote).

**Generator troubleshooting** — if `could not patch routes.go` or `could not patch store`, check that `registerRoutes` and `Close() error` markers exist. Public nav links need `<!-- cais:nav -->` in the layout (or `</nav>`). Run `amarra-cais db migrate` after `g resource` / `g model` / `g auth`.

Console bindings: `store`, `cfg`, `db`, plus any custom keys in `Bindings`. Commands: `help`, `sql`, `reload`, `history`, `!N`/`!!`, `exit`. Arrow keys when stdin is a TTY.

`/logs` — development-only log viewer (direct loopback; forwarding headers are rejected). Shows request + SQL logs.

`/jobs` — queue dashboard (localhost, all envs). Counts, failed retry/discard, scheduled, recurring. `amarra-cais doctor` warns if `jobsui.Register` is missing.

## CLI generator layout

The `amarra-cais` CLI lives in `internal/cli/`. Scaffold templates are split by responsibility so agents can grep a single file instead of loading a 2400-line monolith.

| Path                                                            | Responsibility                                                                            |
| --------------------------------------------------------------- | ----------------------------------------------------------------------------------------- |
| `internal/cli/cli.go`                                           | Command routing (`g`, `destroy`, `db`, …)                                                 |
| `internal/cli/cli_help.go` / `cli_new.go`                       | Help text and `amarra-cais new` parsing (#288)                                            |
| `internal/cli/tpl_scaffold_handlers_*.go`                       | HTML handler templates (home/auth; not `*_test.go`)                                       |
| `internal/cli/doctor.go` / `doctor_env.go` / `doctor_mobile.go` | `amarra-cais doctor` checks (core / env / mobile)                                         |
| `internal/cli/scaffold.go`                                      | `amarra-cais new` orchestration and `writeTemplate`                                       |
| `internal/cli/resource.go`                                      | `amarra-cais g resource` orchestration (writes files, calls patches)                      |
| `internal/cli/resource_gen_tests.go`                            | Generated admin/public handler tests for `g resource` (#288)                              |
| `internal/cli/resource_patch.go`                                | Patches store, routes, layout nav, seeds, main for resources                              |
| `internal/cli/resource_gen_*.go`                                | Resource code generation (store, admin, public, HTML, fields)                             |
| `internal/cli/destroy_unpatch*.go`                              | Destroy AST unpatch: routes, store, layout (#288)                                         |
| `internal/cli/tpl_scaffold_*.go`                                | Embedded `const tpl*` for `amarra-cais new` scaffolding                                   |
| `internal/cli/tpl_scaffold_main.go`                             | `cmd/server/main.go` (full + blank)                                                       |
| `internal/cli/tpl_scaffold_app_core.go`                         | `internal/app/app.go` (full + blank)                                                      |
| `internal/cli/tpl_scaffold_routes.go`                           | `internal/app/routes.go` (full, minimal, blank)                                           |
| `internal/cli/tpl_scaffold_console.go`                          | `cmd/console/main.go`                                                                     |
| `internal/cli/tpl_scaffold_auth.go`                             | Auth Go templates (handler, store, model, migration, tests)                               |
| `internal/cli/tpl_scaffold_auth_pages.go`                       | Auth HTML page templates (`login`, `signup`, reset)                                       |
| `internal/cli/tpl_scaffold_handlers_{home,auth,...}.go`         | HTML handler scaffolds (one domain per file)                                              |
| `internal/cli/tpl_scaffold_web.go`                              | Amarra layout (`#amarra-main` + `amarra.js`)                                              |
| `internal/cli/tpl_stream_chat.go`                               | `amarra-cais g stream chat` templates and handlers                                        |
| `internal/cli/stream.go`                                        | `amarra-cais g stream chat` orchestration                                                 |
| `internal/cli/scaffold_auth.go`                                 | `amarra-cais g auth` orchestration and store/app/route patches                            |
| `internal/cli/patch.go`                                         | AST-safe patches into generated apps (`routes.go`, `store.go`)                            |
| `internal/cli/patch/`                                           | `go/ast` helpers — regex patches break nested `cais.IntParam`                             |
| `internal/cli/pwa_cmd.go`                                       | `amarra-cais pwa` asset writer                                                            |
| `internal/cli/commands.go`                                      | `amarra-cais install`, `css`, `dev` (tailwind + air for .go; templates reload in-process) |
| `internal/cli/destroy.go`                                       | `amarra-cais destroy` — reverses generators                                               |

**Generator tests** (split by domain — run focused suites while editing generators):

| Test file                     | Scope                                    |
| ----------------------------- | ---------------------------------------- |
| `cli_help_test.go`            | `amarra-cais help` output                |
| `cli_new_test.go`             | `amarra-cais new` (full, minimal, blank) |
| `resource_scaffold_*_test.go` | `amarra-cais g resource`                 |
| `scaffold_handler_test.go`    | `amarra-cais g handler` route patching   |
| `scaffold_model_test.go`      | `amarra-cais g model`                    |
| `scaffold_migration_test.go`  | `amarra-cais g migration` numbering      |
| `generate_dryrun_test.go`     | `--dry-run` generators                   |
| `patch_gomod_test.go`         | `replace` directive in scaffolded apps   |

```bash
go test ./internal/cli/... -run TestScaffoldResource -count=1
go test ./internal/cli/... -run TestCLI_New -count=1
go test ./internal/cli/... -count=1
```

**Patch markers** — generated apps must keep `registerRoutes`, `Close() error`, and `<!-- cais:nav -->` (or `</nav>`) for destroy/generator patches to work.

## Framework commands (this repo)

```bash
make test-v         # TDD: verbose Go tests
make test           # Go validation with -race (agent default for backend)
make js-test        # pkg/cais/js + pkg/amarra/js unit tests
make e2e            # Playwright against a generated scaffold (#294)
make lint           # golangci-lint
make format         # prettier --write
make ci             # test + js-test + lint + format-check (full gate)
make build          # bin/amarra-cais
make install-cli    # go install ./cmd/amarra-cais
```

**One-shot validation:** `make ci`  
**Focused TDD:** `go test ./pkg/amarra/view/ -run TestWrite -count=1 -v`  
CI runs Go tests + `npm run js:test` + lint + Prettier + smoke (`amarra-cais new`).

## Production deploy (generated apps)

Cross-compile and ship static assets beside the binary:

```bash
amarra-cais css     # Tailwind → web/static/css/styles.css
amarra-cais build --os linux --arch amd64 -o bin/server-linux
tar czf release.tar.gz bin/server-linux web/static
```

- Guide: `docs/deploy/lightsail-systemd.md`
- Template: `deploy/systemd/cais-app.service.example`
- `amarra-cais doctor` checks `web/static` + `manifest.webmanifest` + `amarra.js`
- Set `STATIC_DIR` / `TEMPLATES_DIR` when `WorkingDirectory` is not the app root
- Dev-only seeds (demo user) do not run when `ENV=production`; use `amarra-cais db seed` for catalog data
- No Vite `web/static/build/` — ship `web/static/js/amarra.js` + CSS

Pre-commit (tests, lint, prettier): `make pre-commit-install` once, then hooks run on every commit.

## Agent code style

See **Clean Code for Agents** above. Project extras:

- Comment **why** on security, SQLite concurrency, CSRF/cookie, Drive vs full HTML, boot-time vs per-request.
- Do not narrate WHAT the code does — names and tests already cover that.
- Prefer file- or func-level provenance over inline noise; agents load whole files.
- Keep generator templates (`tpl_*`) accurate — there is no dogfood app to drift against; rely on CLI scaffold tests.
- Amarra: `view.Write`, `amarraData`, kit `<.form>` / `<.input>` / `<.button>` / `<.flash />`, CSRF `cais_csrf` / `X-CSRF-Token`.
- Password fields: always `fieldPassword` / `fieldInput` with type `password` — eye show/hide is default.
- Do not emit `vite.config.js`, `.svelte`, gonertia, or `HX-Request` checks in new generators.

## Defensive categories (implement only these)

Agents implement the categories listed — do not invent extra ops policy.

- [x] **Rate limits** — `middleware.NewRateLimiter` on login, signup and password reset (and sensitive POSTs)
- [x] **Timeouts** — HTTP server Read/Write/Idle; SSE uses `WriteTimeout: 0` + stream package
- [x] **SQLite busy** — `sqlite.Configure` WAL + `busy_timeout`; short writes during SSE
- [x] **CSRF** — double-submit cookie on state-changing methods
- [x] **Production gate** — `cfg.Validate()` requires `ADMIN_TOKEN` + `APP_URL` + `PORT` in production and rejects invalid explicit env values (#286, #303)
- [ ] **Retries with backoff** — only if adding outbound HTTP clients (mail, webhooks); not for request handlers
- [ ] **Circuit breaker** — not required unless proxying flaky upstreams

## Do not

- Parse templates per request (use `view.Load` once at boot)
- Use inline CSS (use Tailwind classes in templates)
- Mock the database (use SQLite `:memory:`)
- Import `internal/` from `pkg/cais/` or `pkg/amarra/` (avoids import cycles)
- Grow files past ~500 lines without splitting
- Ship features without a test the agent can run headless
- Strip WHY/provenance comments “to clean up”
- Check `HX-Request` or render Inertia JSON in generated apps
- Add `vite.config.js` / Svelte pages to `amarra-cais new`
- Use `$form` store syntax or Svelte 4 `new App()` in scaffolds
- Replace the scaffold Tailwind palette (`ink`/`foam`/`copper`/`tide`) without restyling the kit components that use those classes (`amarra-cais doctor` warns) — re-theming through the `--amarra-*` CSS variables keeps the kit working in both themes
- Emit aggregates, domain events, CQRS, or an `internal/domain` folder from generators / the scaffold
