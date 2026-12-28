package config_test

import (
	"testing"

	"github.com/AutumnsGrove/saffron/internal/config"
)

func from(m map[string]string) (config.Config, error) {
	return config.From(func(k string) string { return m[k] })
}

func TestDefaults(t *testing.T) {
	c, err := from(nil)
	if err != nil || c.Addr != "127.0.0.1:8905" || len(c.FrameOrigins) != 0 {
		t.Fatalf("got %+v %v", c, err)
	}
}

func TestLists(t *testing.T) {
	c, err := from(map[string]string{
		"SAFFRON_ALLOWED_HOSTS": " Box.ts.net , ",
		"SAFFRON_FRAME_ORIGINS": "https://box.ts.net:8903",
	})
	if err != nil || len(c.AllowedHosts) != 1 || c.AllowedHosts[0] != "box.ts.net" || len(c.FrameOrigins) != 1 {
		t.Fatalf("got %+v %v", c, err)
	}
}

func TestRefuses(t *testing.T) {
	for name, m := range map[string]map[string]string{
		"all interfaces":  {"SAFFRON_ADDR": "0.0.0.0:1"},
		"empty host":      {"SAFFRON_ADDR": ":1"},
		"not an address":  {"SAFFRON_ADDR": "nonsense"},
		"wildcard origin": {"SAFFRON_FRAME_ORIGINS": "https://*.ts.net"},
		"header trick":    {"SAFFRON_FRAME_ORIGINS": "https://a; script-src *"},
		"plain http":      {"SAFFRON_FRAME_ORIGINS": "http://box"},
	} {
		if _, err := from(m); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}
