package server_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/AutumnsGrove/saffron/internal/server"
	"github.com/AutumnsGrove/saffron/internal/store"
)

const recipeHost = "box.example.ts.net:8905"

// box is a server with an empty database. Requests go through Origin as the browser would.
type box struct {
	t *testing.T
	h http.Handler
}

func newBox(t *testing.T) *box {
	t.Helper()
	db, err := store.Open(t.Context(), filepath.Join(t.TempDir(), "saffron.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return &box{t: t, h: server.New(server.Config{
		AllowedHosts: []string{"box.example.ts.net"},
		Version:      "r1.abc",
		Web:          fstest.MapFS{"index.html": {Data: []byte("<!doctype html>shell")}},
		Store:        db,
	})}
}

func (b *box) call(method, target, body string) *httptest.ResponseRecorder {
	b.t.Helper()
	var r *http.Request
	if body == "" {
		r = httptest.NewRequestWithContext(b.t.Context(), method, target, nil)
	} else {
		r = httptest.NewRequestWithContext(b.t.Context(), method, target, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
	}
	r.Host = recipeHost
	if method != http.MethodGet {
		r.Header.Set("Origin", "https://"+recipeHost)
	}
	w := httptest.NewRecorder()
	b.h.ServeHTTP(w, r)
	return w
}

const tomato = `{
	"name": "Tomato butter beans",
	"serves": 4,
	"minutes": 35,
	"source": "link",
	"source_url": "https://example.com/tomato-butter-beans",
	"collections": ["Weeknights"],
	"ingredients": [
		{"amount": 2, "unit": "tins", "food": "butter beans", "text": "2 tins butter beans"},
		{"amount": null, "unit": "", "food": "salt", "text": "salt to taste"}
	],
	"steps": [{"text": "Chop the onion and slice the garlic."}]
}`

func TestRecipeBox(t *testing.T) {
	b := newBox(t)

	// Happy: a recipe goes in and comes back whole.
	created := b.call(http.MethodPost, "/api/recipes", tomato)
	if created.Code != http.StatusCreated {
		t.Fatalf("create got %d %s", created.Code, created.Body)
	}
	if got := created.Header().Get("Location"); got != "/api/recipes/1" {
		t.Fatalf("Location %q", got)
	}
	if got := created.Header().Get("Cache-Control"); got != "no-store" {
		t.Fatalf("Cache-Control %q", got)
	}
	var rec store.Recipe
	if err := json.Unmarshal(created.Body.Bytes(), &rec); err != nil {
		t.Fatal(err)
	}
	if rec.ID != 1 || rec.Name != "Tomato butter beans" || rec.Serves != 4 || rec.Minutes != 35 ||
		rec.Source != store.SourceLink || rec.SourceURL != "https://example.com/tomato-butter-beans" {
		t.Fatalf("created %+v", rec)
	}
	if len(rec.Ingredients) != 2 || rec.Ingredients[0].Amount == nil || *rec.Ingredients[0].Amount != 2 ||
		rec.Ingredients[1].Amount != nil {
		t.Fatalf("ingredients %+v", rec.Ingredients)
	}

	// The box lists it as a card, in the collection and out of it.
	for _, tc := range []struct {
		target string
		want   int
	}{
		{"/api/recipes", 1},
		{"/api/recipes?collection=Weeknights", 1},
		{"/api/recipes?collection=Soups", 0},
	} {
		w := b.call(http.MethodGet, tc.target, "")
		if w.Code != http.StatusOK {
			t.Fatalf("%s got %d", tc.target, w.Code)
		}
		var cards []store.RecipeSummary
		if err := json.Unmarshal(w.Body.Bytes(), &cards); err != nil {
			t.Fatal(err)
		}
		if len(cards) != tc.want {
			t.Fatalf("%s got %d cards", tc.target, len(cards))
		}
		if tc.want == 0 && !strings.Contains(w.Body.String(), "[]") {
			t.Fatalf("%s answered %q, want an empty list", tc.target, w.Body)
		}
	}

	// One recipe, whole.
	one := b.call(http.MethodGet, "/api/recipes/1", "")
	if one.Code != http.StatusOK || !strings.Contains(one.Body.String(), "Chop the onion") {
		t.Fatalf("read got %d %s", one.Code, one.Body)
	}

	// Collections.
	cols := b.call(http.MethodGet, "/api/collections", "")
	if cols.Code != http.StatusOK || strings.TrimSpace(cols.Body.String()) != `[{"name":"Weeknights","count":1}]` {
		t.Fatalf("collections got %d %q", cols.Code, cols.Body)
	}

	// Update replaces what was there.
	updated := b.call(http.MethodPut, "/api/recipes/1", `{
		"name": "Tomato beans", "serves": 6, "source": "written",
		"collections": ["Soups"], "steps": [{"text": "Simmer."}]
	}`)
	if updated.Code != http.StatusOK || !strings.Contains(updated.Body.String(), `"name":"Tomato beans"`) {
		t.Fatalf("update got %d %s", updated.Code, updated.Body)
	}
	if cols := b.call(http.MethodGet, "/api/collections", ""); strings.TrimSpace(cols.Body.String()) != `[{"name":"Soups","count":1}]` {
		t.Fatalf("collections after update %q", cols.Body)
	}

	// Sad: gone is gone.
	if w := b.call(http.MethodDelete, "/api/recipes/1", ""); w.Code != http.StatusNoContent || w.Body.Len() != 0 {
		t.Fatalf("delete got %d %q", w.Code, w.Body)
	}
	missing := b.call(http.MethodGet, "/api/recipes/1", "")
	if missing.Code != http.StatusNotFound || !strings.Contains(missing.Body.String(), `"error":"no such recipe"`) {
		t.Fatalf("after delete got %d %s", missing.Code, missing.Body)
	}
}

func TestRecipeBoxRefusals(t *testing.T) {
	b := newBox(t)
	for _, tc := range []struct {
		name, method, target, body string
		want                       int
		mentions                   string
	}{
		{"bad json", http.MethodPost, "/api/recipes", `{`, http.StatusBadRequest, "not a recipe"},
		{"two objects", http.MethodPost, "/api/recipes", `{"name":"A","serves":2} {"name":"B"}`, http.StatusBadRequest, "not a recipe"},
		{"unknown field", http.MethodPost, "/api/recipes", `{"name":"A","serves":2,"colour":"red"}`, http.StatusBadRequest, "not a recipe"},
		{"no name", http.MethodPost, "/api/recipes", `{"serves":2}`, http.StatusBadRequest, "name"},
		{"no serves", http.MethodPost, "/api/recipes", `{"name":"Toast"}`, http.StatusBadRequest, "serves"},
		{"enormous body", http.MethodPost, "/api/recipes", `{"name":"` + strings.Repeat("a", 2<<20) + `"}`, http.StatusBadRequest, "not a recipe"},
		{"update nothing", http.MethodPut, "/api/recipes/42", `{"name":"Toast","serves":2}`, http.StatusNotFound, "no such recipe"},
		{"delete nothing", http.MethodDelete, "/api/recipes/42", "", http.StatusNotFound, "no such recipe"},
		{"read nonsense id", http.MethodGet, "/api/recipes/abc", "", http.StatusNotFound, "no such recipe"},
		{"read zero", http.MethodGet, "/api/recipes/0", "", http.StatusNotFound, "no such recipe"},
		{"wrong method", http.MethodPut, "/api/recipes", `{"name":"Toast","serves":2}`, http.StatusMethodNotAllowed, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := b.call(tc.method, tc.target, tc.body)
			if w.Code != tc.want {
				t.Fatalf("got %d %s, want %d", w.Code, w.Body, tc.want)
			}
			if tc.mentions != "" && !strings.Contains(w.Body.String(), tc.mentions) {
				t.Fatalf("answer %q does not mention %q", w.Body, tc.mentions)
			}
		})
	}
	// A post from another site never reaches the box, even with a perfect recipe.
	r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/recipes", strings.NewReader(tomato))
	r.Host = recipeHost
	r.Header.Set("Origin", "https://evil.example")
	w := httptest.NewRecorder()
	b.h.ServeHTTP(w, r)
	if w.Code != http.StatusForbidden {
		t.Fatalf("foreign origin got %d", w.Code)
	}
	if got := w.Header().Get("Cache-Control"); got != "no-store" {
		t.Fatalf("a refused API answer says Cache-Control %q", got)
	}
	// A foreign Host is refused the same way, and that answer is not cacheable either.
	r = httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/recipes", nil)
	r.Host = "evil.example"
	w = httptest.NewRecorder()
	b.h.ServeHTTP(w, r)
	if w.Code != http.StatusMisdirectedRequest || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("foreign host got %d with Cache-Control %q", w.Code, w.Header().Get("Cache-Control"))
	}
	// Nothing got through.
	if list := b.call(http.MethodGet, "/api/recipes", ""); strings.TrimSpace(list.Body.String()) != "[]" {
		t.Fatalf("box is not empty: %s", list.Body)
	}
}
