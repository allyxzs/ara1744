
package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"sort"
	"strings"
	"testing"
)

func TestHealthDemoPostPage(t *testing.T) {
	h := Handler()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	var health map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &health); err != nil { t.Fatal(err) }
	if health["ok"] != true || health["agente"] != "ara1744" || health["porta"] != float64(17440) {
		t.Errorf("health %+v", health)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "steady") { t.Errorf("demo %s", rec.Body) }
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/plan", strings.NewReader(`{}`)))
	if rec.Code != 400 { t.Errorf("empty POST code %d", rec.Code) }
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if !strings.Contains(rec.Body.String(), "#a78bfa") { t.Error("page accent missing") }
}
func TestI18nSameKeys(t *testing.T) {
	var all map[string]map[string]string
	if err := json.Unmarshal([]byte(DicionariosJSON), &all); err != nil { t.Fatal(err) }
	keys := func(lang string) []string {
		out := []string{}
		for k, v := range all[lang] {
			if strings.TrimSpace(v) == "" { t.Errorf("%s.%s empty", lang, k) }
			out = append(out, k)
		}
		sort.Strings(out)
		return out
	}
	en := strings.Join(keys("en"), ",")
	if strings.Join(keys("pt"), ",") != en || strings.Join(keys("es"), ",") != en {
		t.Error("dictionary key sets differ")
	}
	for _, frag := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`,
		`localStorage.getItem("ara1744-lang") || "en"`, `localStorage.setItem("ara1744-lang"`,
		`<html lang="en">`, "document.documentElement.lang"} {
		if !strings.Contains(PaginaHTML, frag) { t.Errorf("page missing %s", frag) }
	}
	if strings.Contains(PaginaHTML, "http://") || strings.Contains(PaginaHTML, "https://") {
		t.Error("external resource in page")
	}
}
func TestReadmesLink(t *testing.T) {
	files := []string{"README.md", "README.pt-BR.md", "README.es.md"}
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil { t.Fatal(err) }
		head := string(data)
		if len(head) > 1200 { head = head[:1200] }
		for _, other := range files {
			if other != f && !strings.Contains(head, other) { t.Errorf("%s must link %s", f, other) }
		}
		if !strings.Contains(string(data), "assets/demo.gif") { t.Errorf("%s demo.gif", f) }
		if !strings.Contains(string(data), "127.0.0.1:17440") { t.Errorf("%s port", f) }
	}
}
var _ = http.MethodGet
