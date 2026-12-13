package view

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/puppe1990/amarra-cais/pkg/cais"
)

// #410: a 422 re-render ships <dialog open> so the dialog hook can promote it
// to showModal(). Both dialog targets accept the boolean, and a tag without it
// inside {{ range }} must not resolve .Open on the row struct (#43, #302).
func TestKit_modalAndDrawerRenderOpen(t *testing.T) {
	fsys := fstest.MapFS{
		"layouts/app.html": &fstest.MapFile{Data: []byte(`{{ define "app" }}{{ template "content" . }}{{ end }}`)},
		"pages/home.html": &fstest.MapFile{Data: []byte(`{{ define "content" }}
<div amarra-hook="dialog">
  <.modal id="cliente-edit" open>
    <p>Editar</p>
  </.modal>
  <.drawer id="filtros" title="Filtros" open>
    <p>Corpo</p>
  </.drawer>
  {{ range .Rows }}
  <.modal id="row-{{ .ID }}">
    <p>Linha</p>
  </.modal>
  {{ end }}
</div>
{{ end }}`)},
	}
	renderer, err := Load(fsys, nil)
	if err != nil {
		t.Fatal(err)
	}
	rr := httptest.NewRecorder()
	data := map[string]any{"Rows": []struct{ ID int }{{ID: 1}, {ID: 2}}}
	Write(rr, httptest.NewRequest(http.MethodGet, "/", nil), renderer, Page{Layout: "app", Name: "home", Data: data}, cais.Config{})
	body := rr.Body.String()

	for _, want := range []string{
		`id="cliente-edit"`,
		`id="filtros"`,
		`id="row-1"`,
		`id="row-2"`,
		`>Filtros<`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("modal/drawer missing %q in %s", want, body)
		}
	}
	if got := strings.Count(body, " open"); got != 2 {
		t.Errorf("only the two open targets should emit the attribute, got %d in %s", got, body)
	}
}
