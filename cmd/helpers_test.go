package cmd

import (
	"path/filepath"
	"testing"
)

func TestDefaultVaultPathUsesHomePWMDirectory(t *testing.T) {
	home := t.TempDir()

	got := defaultVaultPath(home)
	want := filepath.Join(home, ".config", "pwm", "pwm.dat")
	if got != want {
		t.Fatalf("defaultVaultPath() = %q, want %q", got, want)
	}
}
