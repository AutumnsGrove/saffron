// Package server is the HTTP face of Saffron: the health check, the guards and the embedded app.
//
// There are no accounts. The tailnet is the access boundary, so the guards here only stop a browser
// being used against it: an unknown Host (DNS rebinding) and a foreign Origin (cross-site writes).
package server

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/AutumnsGrove/saffron/internal/store"
	"github.com/AutumnsGrove/saffron/internal/update"
)

// Config is everything the handler needs.
type Config struct {
	// AllowedHosts are names accepted besides loopback, without ports.
	AllowedHosts []string
	// FrameOrigins may show the app in a frame. Empty means nobody.
	FrameOrigins []string
	Version      string
	Web          fs.FS
	Update       update.Dir
	// Store is the SQLite recipe box. Without it the recipe routes are not served.
	Store *store.Store
}

var loopbackHosts = []string{"localhost", "127.0.0.1", "::1"}

// New builds the handler.
func New(cfg Config) http.Handler {
	api := http.NewServeMux()
	api.HandleFunc("GET /api/update", updateState(cfg.Update))
	api.HandleFunc("POST /api/update/check", updateAsk(cfg.Update.Check))
	api.HandleFunc("POST /api/update/apply", updateAsk(cfg.Update.Apply))
	if cfg.Store != nil {
		addRecipeRoutes(api, cfg.Store)
	}

	// "/" takes every method because "/api/" is registered without one: a "GET /" pattern
	// would conflict with it. static answers 405 for the rest.
	mux := http.NewServeMux()
	// Never cache the API (house rule): one place sets it for every endpoint.
	mux.Handle("/api/", noStore(api))
	mux.Handle("/", static(cfg.Web))

	root := http.NewServeMux()
	// Outside the guards so that Meridian and the post-boot check can always reach it.
	root.HandleFunc("GET /healthz", healthz(cfg.Version))
	root.Handle("/", guard(cfg.AllowedHosts, cfg.FrameOrigins, mux))
	return root
}

func healthz(version string) http.HandlerFunc {
	// Two fields, no dependency. A map marshals with sorted keys and cannot fail.
	body, _ := json.Marshal(map[string]string{"status": "ok", "version": version})
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(body)
	}
}

func updateState(dir update.Dir) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(dir.State(time.Now()))
	}
}

func updateAsk(ask func() error) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		if err := ask(); err != nil {
			slog.Error("write update signal", "err", err)
			http.Error(w, "could not write the update request", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusAccepted)
	}
}

// noStoreAPI also covers the refusals guard writes itself, which never reach the middleware.
func noStoreAPI(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, "/api/") {
		w.Header().Set("Cache-Control", "no-store")
	}
}

func noStore(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

func guard(allowed, frames []string, next http.Handler) http.Handler {
	ancestors := "'none'"
	if len(frames) > 0 {
		ancestors = strings.Join(frames, " ")
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !hostAllowed(r.Host, allowed) {
			noStoreAPI(w, r)
			http.Error(w, "unknown host", http.StatusMisdirectedRequest)
			return
		}
		if !safeMethod(r.Method) && !sameOrigin(r) {
			noStoreAPI(w, r)
			http.Error(w, "unknown origin", http.StatusForbidden)
			return
		}
		h := w.Header()
		h.Set("Content-Security-Policy", "frame-ancestors "+ancestors)
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		next.ServeHTTP(w, r)
	})
}

func hostAllowed(hostport string, allowed []string) bool {
	host, _, err := net.SplitHostPort(hostport)
	if err != nil {
		host = strings.Trim(hostport, "[]")
	}
	host = strings.ToLower(host)
	return host != "" && (slices.Contains(loopbackHosts, host) || slices.Contains(allowed, host))
}

func safeMethod(m string) bool {
	return m == http.MethodGet || m == http.MethodHead || m == http.MethodOptions
}

// sameOrigin compares host and port: another port on the same machine is another app.
func sameOrigin(r *http.Request) bool {
	u, err := url.Parse(r.Header.Get("Origin"))
	return err == nil && u.Host != "" && strings.EqualFold(u.Host, r.Host)
}

func static(web fs.FS) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		immutable := strings.HasPrefix(name, "_app/immutable/")
		body, err := fs.ReadFile(web, name)
		if err != nil {
			// A missing hashed asset must not be answered with the shell.
			if immutable {
				http.NotFound(w, r)
				return
			}
			name = "index.html"
			if body, err = fs.ReadFile(web, name); err != nil {
				http.Error(w, "the web app is not built: run make web", http.StatusServiceUnavailable)
				return
			}
		}
		if immutable {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			sum := sha256.Sum256(body)
			w.Header().Set("Cache-Control", "no-cache")
			w.Header().Set("ETag", `"`+hex.EncodeToString(sum[:16])+`"`)
		}
		if strings.HasSuffix(name, ".webmanifest") {
			w.Header().Set("Content-Type", "application/manifest+json")
		}
		http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(body))
	}
}
