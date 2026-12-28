package update_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/AutumnsGrove/saffron/internal/update"
)

var now = time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC)

func put(t *testing.T, dir, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestState(t *testing.T) {
	for _, tc := range []struct {
		name, beat, result string
		installed, hasRes  bool
	}{
		{"happy", "2026-12-28T11:55:00Z\n", `{"status":"ok"}`, true, true},
		{"bad stale", "2026-12-28T10:00:00Z", `{"status":"ok"}`, false, true},
		{"sad garbage", "yesterday", "{half", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			put(t, dir, "heartbeat", tc.beat)
			put(t, dir, "result", tc.result)
			s := update.Dir(dir).State(now)
			if s.Installed != tc.installed || (s.Result != nil) != tc.hasRes || s.Pending {
				t.Fatalf("got %+v", s)
			}
		})
	}
}

func FuzzState(f *testing.F) {
	f.Add("2026-12-28T11:55:00Z", `{"status":"ok"}`)
	f.Add("", "{")
	f.Fuzz(func(t *testing.T, beat, result string) {
		dir := t.TempDir()
		put(t, dir, "heartbeat", beat)
		put(t, dir, "result", result)
		// Whatever the watcher left behind, the reply must still be valid JSON.
		if _, err := json.Marshal(update.Dir(dir).State(now)); err != nil {
			t.Fatal(err)
		}
	})
}
