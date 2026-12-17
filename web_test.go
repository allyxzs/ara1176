package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestHealthAndDemo(t *testing.T) {
	for path, want := range map[string]string{
		"/api/health": `"porta":11760`,
		"/api/demo":   `"score":67`,
		"/":           "ara1176-lang",
	} {
		rec := httptest.NewRecorder()
		handler().ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
		if rec.Code != 200 || !strings.Contains(rec.Body.String(), want) {
			t.Fatalf("%s: %d %s", path, rec.Code, rec.Body.String()[:80])
		}
	}
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/guide",
		strings.NewReader(`{"requests":[{"context":"home","need":"routine","intensity":5}]}`)))
	if rec.Code != http.StatusOK {
		t.Fatalf("post guide: %d", rec.Code)
	}
}
func TestTrilingualPage(t *testing.T) {
	for _, needle := range []string{"en:{", "pt:{", "es:{", "localStorage", "ara1176-lang",
		`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "heat"} {
		if !strings.Contains(pageHTML, needle) {
			t.Fatalf("missing %s", needle)
		}
	}
	for _, key := range []string{"title", "subtitle", "hero", "items", "analyze", "limits", "mapped"} {
		re := regexp.MustCompile(`(^|[,{])` + key + `:"`)
		if n := len(re.FindAllString(pageHTML, -1)); n != 3 {
			t.Fatalf("key %s appears %d times", key, n)
		}
	}
}
func TestReadmes(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, link := range []string{"README.pt-BR.md", "README.es.md", "assets/demo.gif", "127.0.0.1:11760"} {
			if !strings.Contains(string(raw), link) {
				t.Fatalf("%s missing %s", f, link)
			}
		}
	}
}
