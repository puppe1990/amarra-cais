package cli

// migrationStep is a curated breaking change an app owner must apply when moving
// between framework versions. Versions are pinned to CHANGELOG sections (#192).
type migrationStep struct {
	Version string
	Title   string
	Action  string
}

// frameworkMigrations is maintained per release, newest first.
var frameworkMigrations = []migrationStep{
	{Version: "0.29.5", Title: "App service worker rules in web/sw.custom.js", Action: "move custom rules edited directly in web/static/js/sw.js to web/sw.custom.js (injected at the // amarra:sw-custom marker); use self.amarraSwFetchBefore(event, request, url) returning true to bypass framework fetch handlers, then run amarra-cais pwa"},
	{Version: "0.29.4", Title: "Native select clip and app Prettier pre-commit", Action: "run amarra-cais pwa so vendored amarra.js nests the native select; copy .cais-select-search-native from a fresh scaffold input.css (@layer utilities) and rebuild CSS; replace pre-commit/mirrors-prettier with the npx --no-install prettier hook from a fresh scaffold"},
	{Version: "0.29.3", Title: "Refresh service worker and Frame runtime assets", Action: "run amarra-cais pwa to refresh vendored amarra.js and sw.js; the worker and jobs dashboard add the job claim version column automatically"},
	{Version: "0.29.2", Title: "Dialog hook syncs the top layer with the server HTML", Action: "run amarra-cais pwa so vendored amarra.js promotes <dialog open> on connect/422 and releases :modal when a morph drops open; apps can render <.modal open> / <.drawer open> and drop local amarra:morphed workarounds; --bump is still required after changing icons/images/manifest"},
	{Version: "0.29.1", Title: "Drive/Live/theme start extract; generate map", Action: "no public API change. run amarra-cais pwa so vendored amarra.js matches the extracted start listeners; --bump is still required after changing icons/images/manifest"},
	{Version: "0.29.0", Title: "destroy live, stream chat, and job", Action: "amarra-cais destroy now reverses g live, g stream chat and g job through .cais-generated.json; unknown generators list the real names instead of a phantom app"},
	{Version: "0.29.0", Title: "Drive applyHead copies SEO tags; minified amarra.js", Action: "run amarra-cais pwa so vendored amarra.js copies canonical/hreflang/description/og/twitter/JSON-LD on morph (void-tag slash is ignored) and ships the minified IIFE; --bump is still required after changing icons/images/manifest"},
	{Version: "0.28.0", Title: "PaaS CSS needs vendored kit-classes.txt", Action: "copy web/static/css/kit-classes.txt from a fresh scaffold (and keep it in tailwind.config.js content) if PaaS builds CSS before go mod download; otherwise kit utilities such as bg-copper are missing"},
	{Version: "0.28.0", Title: "Production session cookie is __Host-cais_session", Action: "production logins issue __Host-cais_session (Secure, Path=/, no Domain). Leftover cais_session cookies still authenticate until they expire or the user signs out; logout clears both names"},
	{Version: "0.28.0", Title: "Drive outlets, dialog src, network-first /static/js/", Action: "run amarra-cais pwa so vendored amarra.js and sw.js pick up outlets, dialog opener src, and network-first fetch for all of /static/js/; --bump is still required after changing icons/images/manifest"},
	{Version: "0.28.0", Title: "Optional Outlet, LinkTo skip, locale-toggle links, PathLocale", Action: "new public APIs: view.Outlet, LinkTo skip:true, kit locale-toggle links= mode, i18n.PathLocale. Adopt them where useful; existing apps keep working without them"},
	{Version: "0.27.0", Title: "Default front redesigned (scaffold + kit)", Action: "the shipped kit now renders .amarra-btn*/.amarra-field/.amarra-label/.amarra-error and the danger/success variables. Copy the @layer components control block and the palette variables from a fresh scaffold's input.css (or diff yours), add danger/success to tailwind.config.js colours and run amarra-cais css — without them a refreshed kit renders unstyled"},
	{Version: "0.27.0", Title: "Home CTA opens the dashboard", Action: "new home reads %s is running and the CTA carries home.cta_open (Open the dashboard / Abrir o painel) so it no longer doubles the header's Sign in. Copy pages/home.html and the home.cta_open key from a fresh scaffold; nothing breaks if you keep the old copy"},
	{Version: "0.26.0", Title: "Logged-in password change at /settings", Action: "new and g auth emit GET/POST /settings; ChangePassword updates the hash and revokes that user's sessions, then SignOut. A full app already past g auth does not gain the route automatically — copy auth_settings.go, FindUser, ChangePassword, routes and pages/settings.html from a fresh scaffold"},
	{Version: "0.26.0", Title: "doctor warns on missing i18n keys", Action: "amarra-cais doctor reports [warn] when a catalog is missing a key used in templates or Go; it never fails the run. Add the key or fix the literal"},
	{Version: "0.25.1", Title: "pwa stops writing the scaffold welcome image", Action: "run amarra-cais pwa to refresh runtime assets; it no longer recreates web/static/img/go-on-cais.jpg after the app deletes it. doctor now lists the file while the placeholder remains"},
	{Version: "0.25.0", Title: "Third-party iframes need CSP_FRAME_SRC", Action: "SecurityHeaders now emits frame-src 'self'; set CSP_FRAME_SRC=https://host (space-separated for several) to embed a video room, map or player. frame-ancestors 'none' and X-Frame-Options: DENY stay fixed"},
	{Version: "0.24.0", Title: "Tailwind must scan the shipped kit", Action: "copy shippedKitContent() from a fresh amarra-cais new into tailwind.config.js content (go list -m plus pkg/amarra/view/components/**/*.html) and rebuild CSS; otherwise input/button/flash stay unstyled"},
	{Version: "0.24.0", Title: "db rollback requires -- down", Action: "add a -- down section to the migration or pass --allow-record-only; RollbackLastWithOptions{AllowRecordOnly: true} is the programmatic equivalent"},
	{Version: "0.24.0", Title: "Live backoff, permanent rejects and resync", Action: "the client backs off with jitter, stops on close codes 1003/1008/1011, exposes data-amarra-live-state and amarra:live-state, and applies a server resync after dropped events; run amarra-cais pwa --bump"},
	{Version: "0.23.1", Title: "Drive same-id morph reuse docs", Action: "a stable id keeps the same DOM node; listeners and JS properties survive, while value/attributes come from the new HTML and JS-only data-* attributes are removed. Replace dataset.ready init guards with one-time document delegation or teardown (removeEventListener/disconnect/cloneNode) before re-init. No runtime or API change"},
	{Version: "0.23.0", Title: "CSRF Bearer validation; proxied loopback; Drive POST download", Action: "CSRF no longer exempts /api/ or an unvalidated Bearer; session routes under /api/ need csrf_token or X-CSRF-Token, and bearer clients need ADMIN_TOKEN (set it in dev too) or middleware.BearerAPI(prefix, verify). /logs, /jobs and /_dev/reload reject forwarding headers. Drive saves POST file responses as a blob. Run amarra-cais pwa --bump"},
	{Version: "0.22.2", Title: "revalidate CSS/JS; Drive 404 and GET query", Action: "production CSS/JS/webmanifest/sw.js send must-revalidate; fonts/icons keep the year TTL. Drive morphs 404/500 HTML with #amarra-main (404 pushState, 500 does not) and GET forms replace the action query. Run amarra-cais pwa --bump"},
	{Version: "0.22.1", Title: "production static Cache-Control", Action: "production /static 200s send public, max-age=31536000; sw.js is must-revalidate. Drop app wrappers that only set those headers. doctor warns when web/static/fonts exceeds 200 KiB"},
	{Version: "0.22.0", Title: "SignOut and Delete return error", Action: "handle session.Store.Delete and session.SignOut errors in logout and login rotation before redirecting; see docs/security-upgrade.md"},
	{Version: "0.22.0", Title: "admin CRUD requires is_admin", Action: "generated /admin/* CRUD requires users.is_admin plus middleware.RequireAdmin; public signup no longer promotes admin"},
	{Version: "0.21.2", Title: "flash override needs amarra-flash id", Action: "apps overriding web/templates/components/flash.html must keep id=\"amarra-flash\""},
	{Version: "0.15.0", Title: "HTMX removed", Action: "migrate leftover hx-* apps to Views + Drive; Cais v0.11 remains the Inertia product. amarra.js is the only shipped JS bundle"},
	{Version: "0.14.1", Title: "password kit overlay", Action: "rebuild CSS (amarra-cais css) so cais-password-wrap / cais-password-toggle overlay the eye inside <.password>; copy the wrap CSS if the app overrode input.css"},
	{Version: "0.14.0", Title: "PORT required in production", Action: "set PORT=:8080 or PORT=8080 (bare 12-factor numbers work); missing PORT no longer binds :8080 on a shared host"},
	{Version: "0.14.0", Title: "locale-toggle extra locales", Action: "pass locales=\"en,pt,es\" or page .Locales to emit extra language buttons; forms use data-amarra-skip so the cookie applies on a full navigation"},
	{Version: "0.13.3", Title: "Service worker claims /", Action: "in the layout, register(\"/static/js/sw.js\", { scope: \"/\" }); without it the worker stays scoped to /static/js/ and offline.html never intercepts navigations. amarra-cais pwa refreshes amarra.js (Live named-target outerHTML)"},
	{Version: "0.13.3", Title: "g stream chat List/Show maps", Action: "regenerate g stream chat, or pass amarraData maps from List/Show so the layout can read .CSPNonce"},
	{Version: "0.13.2", Title: "Validate rejects invalid explicit env", Action: "fix MAX_BODY_BYTES / PORT / APP_URL / TRUSTED_PROXIES / CSP extras if boot now fails; unset variables still keep their defaults"},
	{Version: "0.13.1", Title: "TokenAuth removed", Action: "replace middleware.TokenAuth with AdminAuth(cfg); the old helper called cais.Load() per request"},
	{Version: "0.13.1", Title: "CSP script-src drops unsafe-inline", Action: "add nonce=\"{{ .CSPNonce }}\" to every inline script in layouts (view.Write injects CSPNonce on map[string]any data); or set CSP_SCRIPT_SRC='unsafe-inline' to restore the old policy"},
	{Version: "0.13.1", Title: "g resource update/delete use PUT and DELETE", Action: "new generators emit PUT /admin/{plural}/{id} and DELETE /admin/{plural}/{id} (edit form _method=put, delete link method delete); existing POST routes keep working until you regenerate"},
	{Version: "0.13.1", Title: "formatMoney and pkg/cais/barcode removed", Action: "if templates call formatMoney, register a local helper; copy Open Food Facts lookup into the app if it imported pkg/cais/barcode"},
	{Version: "0.10.0", Title: "netutil.HealthPayload gained an env argument", Action: "call netutil.HealthPayload(status, port, cfg.Env)"},
	{Version: "0.10.0", Title: "jobs dashboard needs Store.DB()", Action: "add DB() *sql.DB to the Store interface in internal/store/store.go"},
	{Version: "0.10.0", Title: "HTMX assets deprecated", Action: "migrate hx-* templates to Amarra Views + Drive"},
	{Version: "0.9.0", Title: ".cais-generated.json tracks generated files", Action: "regenerate resources or accept that destroy skips untracked files"},
	{Version: "0.6.1", Title: "view.Write defaults dynamic pages to Cache-Control: no-store", Action: "set Page.CacheControl on pages that are safe to cache"},
	{Version: "0.5.0", Title: "writeView argument order changed", Action: "call writeView(w, r, views, cfg, layout, name, data, status)"},
	{Version: "0.3.0", Title: "doctor FAILs on hx-* / gonertia", Action: "finish the HTML-first (Amarra) migration — see docs/migrate-inertia.md"},
}

// migrationsBetween returns the steps strictly newer than from and up to to.
// An unknown from (semverCore{}) returns every step up to to; an unknown to
// (e.g. `latest`) returns every step newer than from (#192).
func migrationsBetween(from, to semverCore) []migrationStep {
	var out []migrationStep
	for _, step := range frameworkMigrations {
		v := parseSemverCore(step.Version)
		if !v.OK {
			continue
		}
		if from.OK && compareSemverCore(v, from) <= 0 {
			continue
		}
		if to.OK && compareSemverCore(v, to) > 0 {
			continue
		}
		out = append(out, step)
	}
	return out
}
