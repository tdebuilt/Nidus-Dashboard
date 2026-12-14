package config

import (
	"path/filepath"
	"slices"
	"testing"
)

func TestTrustedProxiesFromEnv(t *testing.T) {
	t.Setenv("NIDUS_TRUSTED_PROXIES", "10.0.0.2, 172.16.0.5/12,::1")
	cfg, err := Load(filepath.Join(t.TempDir(), "absent.yaml"))
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	want := []string{"10.0.0.2/32", "172.16.0.0/12", "::1/128"}
	if !slices.Equal(cfg.Server.TrustedProxies, want) {
		t.Errorf("expected %v, got %v", want, cfg.Server.TrustedProxies)
	}
}

func TestTrustedProxiesRefusesHostname(t *testing.T) {
	t.Setenv("NIDUS_TRUSTED_PROXIES", "proxy.local")
	if _, err := Load(filepath.Join(t.TempDir(), "absent.yaml")); err == nil {
		t.Error("expected an error for a host name")
	}
}
