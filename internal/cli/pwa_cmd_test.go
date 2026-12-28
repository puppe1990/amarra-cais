package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLI_PWA_MigratesLegacyServiceWorker(t *testing.T) {
	t.Setenv("CAIS_SKIP_TIDY", "1")
	dir := t.TempDir()
	if err := scaffoldNewApp(dir, scaffoldData{
		AppName:    "pwa",
		ModulePath: "github.com/puppe1990/pwa",
	}, true, false); err != nil {
		t.Fatal(err)
	}
	// Simulate pre-#127 SW (cache-first for all /static/).
	legacy := `const CACHE_VERSION = 3;
if (url.pathname.startsWith("/static/")) {
  caches.match(request);
}
`
	swPath := filepath.Join(dir, "web/static/js/sw.js")
	if err := os.WriteFile(swPath, []byte(legacy), 0o644); err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer
	c := &CLI{Out: &buf}
	orig, _ := os.Getwd()
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(orig) })

	if err := c.cmdPWA(nil); err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(swPath)
	if err != nil {
		t.Fatal(err)
	}
	s := string(body)
	if !strings.Contains(s, "/static/js/amarra.js") || !strings.Contains(s, "networkFirst") {
		t.Errorf("sw.js not migrated to network-first amarra.js:\n%s", s)
	}
	if strings.Contains(s, "/static/build/") {
		t.Errorf("sw.js should not treat /static/build/ as the SPA bundle path:\n%s", s)
	}
	if !strings.Contains(s, "CACHE_VERSION = 3") {
		t.Errorf("should preserve CACHE_VERSION=3, got:\n%s", s)
	}
	if !strings.Contains(buf.String(), "sw.js updated") {
		t.Errorf("expected migration message, got:\n%s", buf.String())
	}
}

func TestCLI_PWA_HTMLAppInstallsAmarraNotHTMX(t *testing.T) {
	t.Setenv("CAIS_SKIP_TIDY", "1")
	dir := t.TempDir()
	if err := scaffoldNewApp(dir, scaffoldData{
		AppName:    "pwa",
		ModulePath: "github.com/puppe1990/pwa",
	}, true, false); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(dir, "web/static/js/amarra.js")); err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer
	c := &CLI{Out: &buf}
	orig, _ := os.Getwd()
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(orig) })

	if err := c.cmdPWA(nil); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "web/static/js/amarra.js")); err != nil {
		t.Fatalf("expected amarra.js after pwa: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "web/static/js/htmx.min.js")); err == nil {
		t.Fatal("HTML app PWA must not install htmx")
	}
	for _, rel := range []string{
		"web/static/js/sse-ext.min.js",
		"web/static/js/cais-core.js",
		"web/static/js/cais.js",
	} {
		if _, err := os.Stat(filepath.Join(dir, rel)); err == nil {
			t.Errorf("HTML app PWA must not install %s", rel)
		}
	}
}

// #187: --bump must also refresh vendored assets, not only increment CACHE_VERSION.
func TestCLI_PWA_BumpRefreshesFrameworkAssets(t *testing.T) {
	t.Setenv("CAIS_SKIP_TIDY", "1")
	dir := t.TempDir()
	if err := scaffoldNewApp(dir, scaffoldData{
		AppName:    "pwa",
		ModulePath: "github.com/puppe1990/pwa",
	}, true, false); err != nil {
		t.Fatal(err)
	}
	// Simulate a stale vendored runtime after a framework upgrade.
	amarraJS := filepath.Join(dir, "web/static/js/amarra.js")
	stale := []byte("// stale runtime")
	if err := os.WriteFile(amarraJS, stale, 0o644); err != nil {
		t.Fatal(err)
	}

	c := &CLI{Out: &bytes.Buffer{}}
	orig, _ := os.Getwd()
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(orig) })

	if err := c.cmdPWA([]string{"--bump"}); err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(amarraJS)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) == string(stale) {
		t.Error("--bump left amarra.js stale; it must refresh vendored assets (#187)")
	}
	sw, err := os.ReadFile(filepath.Join(dir, "web/static/js/sw.js"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(sw), "CACHE_VERSION = 2") {
		t.Errorf("expected bumped CACHE_VERSION, got:\n%s", sw)
	}
}

// #186: a plain refresh must keep app branding; --force is the explicit reset.
func TestCLI_PWA_PreservesBrandAssetsUnlessForced(t *testing.T) {
	t.Setenv("CAIS_SKIP_TIDY", "1")
	dir := t.TempDir()
	if err := scaffoldNewApp(dir, scaffoldData{
		AppName:    "pwa",
		ModulePath: "github.com/puppe1990/pwa",
	}, true, false); err != nil {
		t.Fatal(err)
	}
	manifest := filepath.Join(dir, "web/static/manifest.webmanifest")
	custom := `{"name":"Cifra","display":"standalone"}`
	if err := os.WriteFile(manifest, []byte(custom), 0o644); err != nil {
		t.Fatal(err)
	}

	c := &CLI{Out: &bytes.Buffer{}}
	orig, _ := os.Getwd()
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(orig) })

	if err := c.cmdPWA(nil); err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != custom {
		t.Errorf("plain pwa clobbered the app manifest:\n%s", body)
	}

	if err := c.cmdPWA([]string{"--force"}); err != nil {
		t.Fatal(err)
	}
	body, err = os.ReadFile(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) == custom {
		t.Error("--force should rewrite the manifest with framework defaults")
	}
}

// #421: `amarra-cais pwa` regenerates sw.js from the embedded template; rules
// kept in web/sw.custom.js must survive pwa runs (Hora Solar PDF bypass case).
func TestCLI_PWA_PreservesSWCustomRules(t *testing.T) {
	t.Setenv("CAIS_SKIP_TIDY", "1")
	dir := t.TempDir()
	if err := scaffoldNewApp(dir, scaffoldData{
		AppName:    "pwa",
		ModulePath: "github.com/puppe1990/pwa",
	}, true, false); err != nil {
		t.Fatal(err)
	}
	rule := `self.amarraSwFetchBefore = (event, request, url) =>
  /^\/projetos\/\d+\/(pdf|xlsx|docx|dwg|dxf|svg)\//.test(url.pathname);`
	customPath := filepath.Join(dir, "web", "sw.custom.js")
	if err := os.WriteFile(customPath, []byte(rule+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	c := &CLI{Out: &bytes.Buffer{}}
	orig, _ := os.Getwd()
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(orig) })

	for _, args := range [][]string{nil, nil, {"--bump"}} {
		if err := c.cmdPWA(args); err != nil {
			t.Fatal(err)
		}
		body, err := os.ReadFile(filepath.Join(dir, "web/static/js/sw.js"))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(body), rule) {
			t.Fatalf("pwa %v dropped web/sw.custom.js rules:\n%s", args, body)
		}
	}
	got, err := os.ReadFile(customPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != rule+"\n" {
		t.Errorf("web/sw.custom.js was rewritten:\n%s", got)
	}
}

func TestCLI_PWA_Bump(t *testing.T) {
	t.Setenv("CAIS_SKIP_TIDY", "1")
	dir := t.TempDir()
	if err := scaffoldNewApp(dir, scaffoldData{
		AppName:    "pwa",
		ModulePath: "github.com/puppe1990/pwa",
	}, true, false); err != nil {
		t.Fatal(err)
	}

	c := &CLI{Out: &bytes.Buffer{}}
	orig, _ := os.Getwd()
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(orig) })

	if err := c.cmdPWA([]string{"--bump"}); err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(filepath.Join(dir, "web/static/js/sw.js"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), "CACHE_VERSION = 2") {
		t.Errorf("expected bumped CACHE_VERSION, got:\n%s", body)
	}
}
