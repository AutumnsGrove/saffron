package main

import (
	"bytes"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func env(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

func TestHealthcheck(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status int
		ok     bool
	}{{"happy", http.StatusOK, true}, {"bad", http.StatusInternalServerError, false}} {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(tc.status) }))
			defer srv.Close()
			_, port, err := net.SplitHostPort(srv.Listener.Addr().String())
			if err != nil {
				t.Fatal(err)
			}
			if err := healthcheck(t.Context(), ":"+port); (err == nil) != tc.ok {
				t.Fatalf("got %v", err)
			}
		})
	}
}

func TestSnapshotAndDoctor(t *testing.T) {
	dir := t.TempDir()
	getenv := env(map[string]string{
		"SAFFRON_DATA_DIR":   filepath.Join(dir, "data"),
		"SAFFRON_UPDATE_DIR": filepath.Join(dir, "signal"),
	})
	var out bytes.Buffer
	if err := run(t.Context(), []string{"snapshot"}, getenv, &out); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "data", "backups", "pre-update.db")); err != nil {
		t.Fatal(err)
	}
	// With no watcher heartbeat the doctor says so and fails.
	if err := run(t.Context(), []string{"doctor"}, getenv, &out); err == nil || !strings.Contains(out.String(), "FAIL update watcher") {
		t.Fatalf("got %v\n%s", err, out.String())
	}
	if err := run(t.Context(), []string{"nonsense"}, getenv, &out); err == nil {
		t.Fatal("an unknown command must fail")
	}
}
