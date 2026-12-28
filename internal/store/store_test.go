package store_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/AutumnsGrove/saffron/internal/store"
)

func TestOpenSnapshotRestore(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "data", "a.db")
	s, err := store.Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("database mode %v %v", info.Mode(), err)
	}
	copyTo := filepath.Join(dir, "restore", "a.db")
	for range 2 { // the second run replaces the first
		if err = s.Snapshot(t.Context(), copyTo); err != nil {
			t.Fatal(err)
		}
	}
	restored, err := store.Open(t.Context(), copyTo)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = restored.Close() }()
	want, _ := s.Version(t.Context())
	got, err := restored.Version(t.Context())
	if err != nil || got != want || got == 0 {
		t.Fatalf("restored version %d want %d %v", got, want, err)
	}
}

func TestOpenRefusesGarbage(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.db")
	if err := os.WriteFile(path, []byte("this is not a database, not even slightly"), 0o600); err != nil {
		t.Fatal(err)
	}
	if s, err := store.Open(t.Context(), path); err == nil {
		_ = s.Close()
		t.Fatal("opened garbage")
	}
}
