package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadReadsWebDAVSyncConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	writeFile(t, path, `
[sync]
provider = "webdav"
remote_path = "/pwm/pwm.dat"

[sync.webdav]
url = "https://alist.example.com/dav/"
username = "pwm"
password = "app-password"
`)

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.Sync.Provider != "webdav" {
		t.Fatalf("provider = %q, want webdav", cfg.Sync.Provider)
	}
	if cfg.Sync.RemotePath != "/pwm/pwm.dat" {
		t.Fatalf("remote_path = %q", cfg.Sync.RemotePath)
	}
	if cfg.Sync.WebDAV.URL != "https://alist.example.com/dav/" {
		t.Fatalf("url = %q", cfg.Sync.WebDAV.URL)
	}
	if cfg.Sync.WebDAV.Username != "pwm" || cfg.Sync.WebDAV.Password != "app-password" {
		t.Fatalf("unexpected WebDAV credentials: %#v", cfg.Sync.WebDAV)
	}
}

func TestLoadRejectsMissingSyncProvider(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	writeFile(t, path, `
[sync]
remote_path = "/pwm/pwm.dat"
`)

	_, err := Load(path)
	if err == nil {
		t.Fatal("expected missing provider error")
	}
}

func writeFile(t *testing.T, path, contents string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(contents), 0600); err != nil {
		t.Fatalf("write config: %v", err)
	}
}
