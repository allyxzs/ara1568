
package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestHealthAndDemo(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"agente":"ara1568"`) ||
		!strings.Contains(rec.Body.String(), `"porta":15680`) {
		t.Fatalf("health %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	var res Result
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil || res.Summary.Count != 6 {
		t.Fatalf("demo %v %+v", err, res.Summary)
	}
}

func TestPostReviewAndInvalid(t *testing.T) {
	body := `{"works":[{"title":"X","totalClaims":10,"citedClaims":10,"sources":5,"peerReviewedSources":5}]}`
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/review", strings.NewReader(body)))
	if rec.Code != 200 {
		t.Fatalf("post %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/review", strings.NewReader("{nope")))
	if rec.Code != 400 {
		t.Fatalf("invalid should be 400, got %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/nope", nil))
	if rec.Code != 404 {
		t.Fatalf("404 expected, got %d", rec.Code)
	}
	var _ = http.StatusOK
}

func TestTrilingualDictionariesAndPage(t *testing.T) {
	var dicts map[string]map[string]string
	if err := json.Unmarshal([]byte(dicionariosJSON), &dicts); err != nil {
		t.Fatal(err)
	}
	if len(dicts) != 3 {
		t.Fatalf("langs %d", len(dicts))
	}
	for lang, d := range dicts {
		if len(d) != len(dicts["en"]) {
			t.Fatalf("%s keys %d vs en %d", lang, len(d), len(dicts["en"]))
		}
		for k, v := range d {
			if strings.TrimSpace(v) == "" {
				t.Fatalf("%s.%s empty", lang, k)
			}
			if _, ok := dicts["en"][k]; !ok {
				t.Fatalf("%s has extra key %s", lang, k)
			}
		}
	}
	for _, needle := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`,
		`localStorage.getItem("ara1568-lang") || "en"`, `localStorage.setItem("ara1568-lang"`,
		`<html lang="en">`} {
		if !strings.Contains(pageHTML, needle) {
			t.Fatalf("page missing %s", needle)
		}
	}
	if strings.Contains(pageHTML, "https://") {
		t.Fatal("page must not load external resources")
	}
}

func TestReadmesLinkEachOther(t *testing.T) {
	files := []string{"README.md", "README.pt-BR.md", "README.es.md"}
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		text := string(raw)
		head := text
		if len(head) > 1200 {
			head = head[:1200]
		}
		for _, other := range files {
			if other != f && !strings.Contains(head, other) {
				t.Fatalf("%s must link %s at top", f, other)
			}
		}
		if !strings.Contains(text, "assets/demo.gif") || !strings.Contains(text, "127.0.0.1:15680") {
			t.Fatalf("%s missing demo.gif/port", f)
		}
	}
}
