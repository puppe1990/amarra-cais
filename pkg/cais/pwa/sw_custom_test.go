package pwa

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const swCustomRule = `self.amarraSwFetchBefore = (event, request, url) =>
  /^\/projetos\/\d+\/(pdf|xlsx|docx|dwg|dxf|svg)\//.test(url.pathname);`

func writeSWCustom(t *testing.T, dir, body string) string {
	t.Helper()
	path := filepath.Join(dir, "web", "sw.custom.js")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func readGeneratedSW(t *testing.T, dir string) string {
	t.Helper()
	body, err := os.ReadFile(filepath.Join(dir, "web", "static", "js", "sw.js"))
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}

func TestServiceWorkerTemplate_hasCustomHookPoint(t *testing.T) {
	data, err := assets.ReadFile("assets/sw.js")
	if err != nil {
		t.Fatal(err)
	}
	source := string(data)
	for _, want := range []string{
		"// amarra:sw-custom",
		"self.amarraSwFetchBefore(event, request, url)",
	} {
		if !strings.Contains(source, want) {
			t.Errorf("embedded sw.js missing %q", want)
		}
	}
}

// #421: app rules in web/sw.custom.js must land inside the generated sw.js
// before the framework fetch listener, and survive every `amarra-cais pwa`.
func TestSyncServiceWorker_injectsWebSWCustomRules(t *testing.T) {
	dir := t.TempDir()
	customPath := writeSWCustom(t, dir, swCustomRule+"\n")

	updated, _, err := SyncServiceWorker(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !updated {
		t.Error("expected updated=true when first writing sw.js with custom rules")
	}
	body := readGeneratedSW(t, dir)
	if !strings.Contains(body, swCustomRule) {
		t.Errorf("generated sw.js missing rules from web/sw.custom.js:\n%s", body)
	}
	if strings.Contains(body, "// amarra:sw-custom") {
		t.Errorf("marker should be replaced by custom rules:\n%s", body)
	}
	customAt := strings.Index(body, "self.amarraSwFetchBefore = (event")
	listenerAt := strings.Index(body, `self.addEventListener("fetch"`)
	if customAt < 0 || listenerAt < 0 || customAt > listenerAt {
		t.Error("custom rules must appear before the framework fetch listener")
	}
	hookAt := strings.Index(body, "self.amarraSwFetchBefore(event, request, url)")
	logoutAt := strings.Index(body, `url.pathname === "/logout"`)
	if hookAt < 0 || logoutAt < 0 || hookAt > logoutAt {
		t.Error("custom fetch hook must run before framework fetch handlers")
	}
	if got, err := os.ReadFile(customPath); err != nil || string(got) != swCustomRule+"\n" {
		t.Errorf("web/sw.custom.js should stay untouched, got %q (err %v)", got, err)
	}
}

func TestSyncServiceWorker_customRulesFollowFileChanges(t *testing.T) {
	dir := t.TempDir()
	customPath := writeSWCustom(t, dir, swCustomRule+"\n")
	if _, _, err := SyncServiceWorker(dir); err != nil {
		t.Fatal(err)
	}

	updated, _, err := SyncServiceWorker(dir)
	if err != nil {
		t.Fatal(err)
	}
	if updated {
		t.Error("re-syncing unchanged custom rules should be idempotent")
	}

	replacement := `self.amarraSwFetchBefore = (event, request, url) => url.pathname.startsWith("/downloads/");`
	if err := os.WriteFile(customPath, []byte(replacement+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	updated, _, err = SyncServiceWorker(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !updated {
		t.Error("changing web/sw.custom.js should rewrite sw.js")
	}
	body := readGeneratedSW(t, dir)
	if !strings.Contains(body, replacement) {
		t.Errorf("sw.js did not pick up updated custom rules:\n%s", body)
	}
	if strings.Contains(body, "projetos") {
		t.Errorf("stale custom rules remained after replacement:\n%s", body)
	}
}

func TestSyncServiceWorker_withoutCustomRemovesRules(t *testing.T) {
	dir := t.TempDir()
	customPath := writeSWCustom(t, dir, swCustomRule+"\n")
	if _, _, err := SyncServiceWorker(dir); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(customPath); err != nil {
		t.Fatal(err)
	}

	updated, _, err := SyncServiceWorker(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !updated {
		t.Error("removing web/sw.custom.js should rewrite sw.js")
	}
	body := readGeneratedSW(t, dir)
	if strings.Contains(body, "self.amarraSwFetchBefore = (event") || strings.Contains(body, "projetos") {
		t.Errorf("custom rules remained after deleting web/sw.custom.js:\n%s", body)
	}
	if strings.Contains(body, "// amarra:sw-custom") {
		t.Errorf("unused marker should not stay in generated sw.js:\n%s", body)
	}
}

func TestSyncServiceWorker_keepsCustomRulesAcrossTemplateRewrite(t *testing.T) {
	dir := t.TempDir()
	writeSWCustom(t, dir, swCustomRule+"\n")
	if _, _, err := SyncServiceWorker(dir); err != nil {
		t.Fatal(err)
	}
	swPath := filepath.Join(dir, "web", "static", "js", "sw.js")
	if err := os.WriteFile(swPath, []byte("// older framework template\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, _, err := SyncServiceWorker(dir); err != nil {
		t.Fatal(err)
	}
	body := readGeneratedSW(t, dir)
	if !strings.Contains(body, swCustomRule) {
		t.Errorf("custom rules lost when regenerating sw.js:\n%s", body)
	}
	if strings.Contains(body, "older framework template") {
		t.Errorf("framework template was not refreshed:\n%s", body)
	}
}

func TestInjectSWCustom_missingMarkerRefusesCustomRules(t *testing.T) {
	if _, err := injectSWCustom("// no marker here\n", swCustomRule); err == nil {
		t.Fatal("expected an error when the template lacks the custom marker")
	}
	out, err := injectSWCustom("// no marker here\n", "")
	if err != nil {
		t.Fatalf("empty custom rules should not require the marker: %v", err)
	}
	if out != "// no marker here\n" {
		t.Errorf("template changed unexpectedly: %q", out)
	}
}
