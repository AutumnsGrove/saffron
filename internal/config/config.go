// Package config reads the settings from the environment.
package config

import (
	"fmt"
	"net"
	"path/filepath"
	"strings"
)

// Config is what the binary needs to run.
type Config struct {
	Addr      string
	DataDir   string
	UpdateDir string
	// AllowedHosts are names accepted besides loopback, without ports.
	AllowedHosts []string
	// FrameOrigins may show this app in a frame, for example the desktop. Empty means nobody.
	FrameOrigins []string
}

// DatabasePath is the one database file. The update watcher restores a snapshot over it.
func (c Config) DatabasePath() string { return filepath.Join(c.DataDir, "saffron.db") }

// From reads SAFFRON_* variables and refuses to listen anywhere but loopback.
func From(getenv func(string) string) (Config, error) {
	or := func(key, fallback string) string {
		if v := getenv(key); v != "" {
			return v
		}
		return fallback
	}
	c := Config{
		Addr:      or("SAFFRON_ADDR", "127.0.0.1:8905"),
		DataDir:   or("SAFFRON_DATA_DIR", "data"),
		UpdateDir: or("SAFFRON_UPDATE_DIR", "update-signal"),
	}
	host, _, err := net.SplitHostPort(c.Addr)
	if ip := net.ParseIP(host); err != nil || (host != "localhost" && (ip == nil || !ip.IsLoopback())) {
		return Config{}, fmt.Errorf("SAFFRON_ADDR %q must be a loopback address: tailscale serve is the way in", c.Addr)
	}
	for _, h := range list(getenv("SAFFRON_ALLOWED_HOSTS")) {
		c.AllowedHosts = append(c.AllowedHosts, strings.ToLower(h))
	}
	for _, o := range list(getenv("SAFFRON_FRAME_ORIGINS")) {
		// An origin goes into a response header, so only a plain https origin is accepted.
		if !strings.HasPrefix(o, "https://") || strings.ContainsAny(o[len("https://"):], "/;, '\"*") {
			return Config{}, fmt.Errorf("SAFFRON_FRAME_ORIGINS: %q is not an https origin", o)
		}
		c.FrameOrigins = append(c.FrameOrigins, o)
	}
	return c, nil
}

func list(s string) []string {
	var out []string
	for part := range strings.SplitSeq(s, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}
