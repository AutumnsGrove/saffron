package server_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/AutumnsGrove/saffron/internal/server"
	"github.com/AutumnsGrove/saffron/internal/update"
)

func newHandler() http.Handler {
	return server.New(server.Config{
		AllowedHosts: []string{"box.example.ts.net"},
		Version:      "r1.abc",
		Web: fstest.MapFS{
			"index.html":              {Data: []byte("<!doctype html>shell")},
			"_app/immutable/a.123.js": {Data: []byte("a")},
		},
	})
}

func do(t *testing.T, method, target, host string, header map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequestWithContext(t.Context(), method, target, nil)
	r.Host = host
	for k, v := range header {
		r.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	newHandler().ServeHTTP(w, r)
	return w
}

func TestHealthzHappyReturnsExactlyTwoFields(t *testing.T) {
	// Any Host: the probes must reach it (house sheet 2.6).
	w := do(t, http.MethodGet, "/healthz", "anything:1", nil)
	var body map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if w.Code != http.StatusOK || len(body) != 2 || body["status"] != "ok" || body["version"] != "r1.abc" {
		t.Fatalf("got %d %v", w.Code, body)
	}
}

func TestHostGuard(t *testing.T) {
	for _, tc := range []struct {
		name, host string
		want       int
	}{
		{"happy allowlisted", "box.example.ts.net:8905", http.StatusOK},
		{"happy loopback", "127.0.0.1:8905", http.StatusOK},
		{"happy loopback v6", "[::1]:8905", http.StatusOK},
		{"bad rebinding", "evil.example", http.StatusMisdirectedRequest},
		{"sad empty", "", http.StatusMisdirectedRequest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := do(t, http.MethodGet, "/", tc.host, nil).Code; got != tc.want {
				t.Fatalf("got %d, want %d", got, tc.want)
			}
		})
	}
}

func TestOriginGuardOnStateChanges(t *testing.T) {
	const host = "box.example.ts.net:8905"
	for _, tc := range []struct {
		name, origin string
		want         int
	}{
		// 405 means the guard let it through to a server that has no write routes yet.
		{"happy same origin", "https://" + host, http.StatusMethodNotAllowed},
		{"bad other site", "https://evil.example", http.StatusForbidden},
		// A different port is a different app, even on the same machine.
		{"bad sibling app", "https://box.example.ts.net:8893", http.StatusForbidden},
		{"sad missing", "", http.StatusForbidden},
		{"sad opaque", "null", http.StatusForbidden},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := map[string]string{}
			if tc.origin != "" {
				h["Origin"] = tc.origin
			}
			if got := do(t, http.MethodPost, "/", host, h).Code; got != tc.want {
				t.Fatalf("got %d, want %d", got, tc.want)
			}
		})
	}
}

func TestShellCachingHeaders(t *testing.T) {
	const host = "127.0.0.1"
	shell := do(t, http.MethodGet, "/", host, nil)
	etag := shell.Header().Get("ETag")
	if shell.Header().Get("Cache-Control") != "no-cache" || etag == "" {
		t.Fatalf("shell headers %v", shell.Header())
	}
	if got := do(t, http.MethodGet, "/", host, map[string]string{"If-None-Match": etag}).Code; got != http.StatusNotModified {
		t.Fatalf("revalidation got %d", got)
	}
	asset := do(t, http.MethodGet, "/_app/immutable/a.123.js", host, nil)
	if got := asset.Header().Get("Cache-Control"); got != "public, max-age=31536000, immutable" {
		t.Fatalf("asset Cache-Control %q", got)
	}
}

func TestUnknownPaths(t *testing.T) {
	const host = "127.0.0.1"
	if w := do(t, http.MethodGet, "/some/route", host, nil); w.Code != http.StatusOK || w.Body.String() != "<!doctype html>shell" {
		t.Fatalf("app route got %d %q", w.Code, w.Body)
	}
	for _, p := range []string{"/api/nothing", "/_app/immutable/missing.js"} {
		if got := do(t, http.MethodGet, p, host, nil).Code; got != http.StatusNotFound {
			t.Fatalf("%s got %d", p, got)
		}
	}
}

func TestNobodyMayFrameByDefault(t *testing.T) {
	w := do(t, http.MethodGet, "/", "127.0.0.1", nil)
	if got := w.Header().Get("Content-Security-Policy"); got != "frame-ancestors 'none'" {
		t.Fatalf("CSP %q", got)
	}
}

func TestAllowedOriginMayFrame(t *testing.T) {
	h := server.New(server.Config{FrameOrigins: []string{"https://box.example.ts.net:8903"}, Web: fstest.MapFS{"index.html": {}}})
	r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
	r.Host = "127.0.0.1"
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if got := w.Header().Get("Content-Security-Policy"); got != "frame-ancestors https://box.example.ts.net:8903" {
		t.Fatalf("CSP %q", got)
	}
}

func TestUpdateRequests(t *testing.T) {
	dir := t.TempDir()
	h := server.New(server.Config{Web: fstest.MapFS{"index.html": {}}, Update: update.Dir(dir)})
	call := func(method, path, origin string) *httptest.ResponseRecorder {
		r := httptest.NewRequestWithContext(t.Context(), method, path, nil)
		r.Host = "127.0.0.1"
		r.Header.Set("Origin", origin)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	if got := call(http.MethodPost, "/api/update/apply", "https://evil.example").Code; got != http.StatusForbidden {
		t.Fatalf("a foreign page got %d", got)
	}
	if got := call(http.MethodPost, "/api/update/apply", "http://127.0.0.1").Code; got != http.StatusAccepted {
		t.Fatalf("apply got %d", got)
	}
	asked, err := os.ReadFile(filepath.Join(dir, "requested"))
	if err != nil || strings.TrimSpace(string(asked)) != "latest" {
		t.Fatalf("asked %q %v", asked, err)
	}
	if w := call(http.MethodGet, "/api/update", ""); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"installed":false`) {
		t.Fatalf("state %d %s", w.Code, w.Body)
	}
}
