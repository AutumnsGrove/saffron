// Package update is the app's half of the update handshake: files in a directory the host watcher
// reads. The app never names an image and never touches Docker (docs/UPDATE.md).
package update

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Dir is the signal directory.
type Dir string

// State is what the watcher last said. Available and Result are passed through as it wrote them.
type State struct {
	Installed bool            `json:"installed"`
	Pending   bool            `json:"pending"`
	Available json.RawMessage `json:"available,omitempty"`
	Result    json.RawMessage `json:"result,omitempty"`
}

// The watcher's timer beats every 10 minutes; two missed beats and a bit means it is gone.
const staleAfter = 25 * time.Minute

// Larger than anything the watcher writes.
const maxFile = 16 << 10

// Check asks the watcher to look for a newer image.
func (d Dir) Check() error { return d.write("check", "latest") }

// Apply asks the watcher to install the newest image.
func (d Dir) Apply() error { return d.write("requested", "latest") }

// State reads the watcher's files. A missing or broken one is left out, never an error.
func (d Dir) State(now time.Time) State {
	_, err := os.Stat(filepath.Join(string(d), "requested"))
	return State{
		Installed: d.Alive(now) == nil,
		Pending:   err == nil,
		Available: d.readJSON("available.json"),
		Result:    d.readJSON("result"),
	}
}

// Alive reports why the watcher looks absent, or nil.
func (d Dir) Alive(now time.Time) error {
	raw, err := d.read("heartbeat")
	if err != nil {
		return errors.New("the updater is not installed: no heartbeat")
	}
	at, err := time.Parse(time.RFC3339, strings.TrimSpace(string(raw)))
	if err != nil {
		return fmt.Errorf("unreadable heartbeat: %w", err)
	}
	if now.Sub(at) > staleAfter {
		return fmt.Errorf("the last heartbeat was %s ago", now.Sub(at).Round(time.Minute))
	}
	return nil
}

func (d Dir) read(name string) ([]byte, error) {
	f, err := os.Open(filepath.Join(string(d), name)) //nolint:gosec // names are constants
	if err != nil {
		return nil, fmt.Errorf("open signal: %w", err)
	}
	defer func() { _ = f.Close() }()
	return io.ReadAll(io.LimitReader(f, maxFile))
}

func (d Dir) readJSON(name string) json.RawMessage {
	raw, err := d.read(name)
	if err != nil || !json.Valid(raw) {
		return nil
	}
	return raw
}

// write is atomic, so the watcher never sees half a file.
func (d Dir) write(name, word string) error {
	if err := os.MkdirAll(string(d), 0o750); err != nil {
		return fmt.Errorf("make signal directory: %w", err)
	}
	tmp := filepath.Join(string(d), "."+name+".tmp")
	if err := os.WriteFile(tmp, []byte(word+"\n"), 0o600); err != nil {
		return fmt.Errorf("write signal: %w", err)
	}
	if err := os.Rename(tmp, filepath.Join(string(d), name)); err != nil {
		return fmt.Errorf("publish signal: %w", err)
	}
	return nil
}
