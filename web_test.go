package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestHealthDemoAndPost(t *testing.T) {
	h := handler(19840)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"agente":"ara1984"`) {
		t.Fatalf("health: %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != 200 {
		t.Fatalf("demo: %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/api/plan", strings.NewReader(`{"dish": "pasta", "light": "window_side", "angle": "45_degrees", "props": 4, "shots": 6}`))
	h.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("post: %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	req = httptest.NewRequest("POST", "/api/plan", strings.NewReader(`{}`))
	h.ServeHTTP(rec, req)
	if rec.Code != 400 {
		t.Fatalf("invalid post should be 400, got %d", rec.Code)
	}
}

func TestPageTrilingual(t *testing.T) {
	for _, marker := range []string{`"en"`, `"pt"`, `"es"`, "localStorage", `data-lang="pt"`, `data-lang="es"`} {
		if !strings.Contains(paginaHTML, marker) {
			t.Errorf("page missing %s", marker)
		}
	}
	start := strings.Index(paginaHTML, "var I18N=")
	end := strings.Index(paginaHTML, ";\nvar FIELDS")
	if start < 0 || end < 0 {
		t.Fatal("i18n block not found")
	}
	var dict map[string]map[string]string
	if err := json.Unmarshal([]byte(paginaHTML[start+len("var I18N="):end]), &dict); err != nil {
		t.Fatal(err)
	}
	for _, lang := range []string{"pt", "es"} {
		if len(dict[lang]) != len(dict["en"]) {
			t.Errorf("%s has %d keys, en has %d", lang, len(dict[lang]), len(dict["en"]))
		}
		for k := range dict["en"] {
			if _, ok := dict[lang][k]; !ok {
				t.Errorf("%s missing key %s", lang, k)
			}
		}
	}
}

func TestReadmesTrilingual(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		for _, link := range []string{"README.pt-BR.md", "README.es.md", "assets/demo.gif", "assets/print.png"} {
			if !strings.Contains(string(data), link) {
				t.Errorf("%s missing link %s", f, link)
			}
		}
	}
	_ = http.MethodGet
}
