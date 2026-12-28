package pwa

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	swCustomRelPath = "web/sw.custom.js"
	swCustomMarker  = "// amarra:sw-custom"
	swCustomHeader  = "// #421: injected from web/sw.custom.js by amarra-cais pwa; edits to sw.js are overwritten."
	swCustomFooter  = "// #421: end web/sw.custom.js"
)

// readSWCustom returns the app-owned rules injected into generated sw.js.
// A missing file is the normal no-customizations case; other read errors fail
// the sync instead of silently dropping the app rules (#421).
func readSWCustom(appDir string) (string, error) {
	path := filepath.Join(appDir, filepath.FromSlash(swCustomRelPath))
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("read %s: %w", swCustomRelPath, err)
	}
	return string(data), nil
}

// injectSWCustom replaces the template marker line with the app rules. The
// marker only exists in the embedded template; generated sw.js keeps plain JS
// (plus provenance comments) so service workers stay easy to inspect.
func injectSWCustom(tpl, custom string) (string, error) {
	rules := strings.TrimRight(custom, "\n")
	lines := strings.Split(tpl, "\n")
	out := make([]string, 0, len(lines)+1)
	found := false
	for _, line := range lines {
		if strings.TrimSpace(line) != swCustomMarker {
			out = append(out, line)
			continue
		}
		found = true
		if strings.TrimSpace(rules) != "" {
			out = append(out, swCustomHeader, rules, swCustomFooter)
		}
	}
	if !found && strings.TrimSpace(rules) != "" {
		return "", fmt.Errorf("sw.js template missing %s marker", swCustomMarker)
	}
	return strings.Join(out, "\n"), nil
}
