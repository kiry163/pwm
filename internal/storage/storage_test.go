package storage

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestSaveVaultCreatesBackupWhenOverwriting(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pwm.dat")
	first := &Vault{Salt: []byte("first-salt"), Data: []byte("first-data")}
	second := &Vault{Salt: []byte("second-salt"), Data: []byte("second-data")}

	if err := SaveVault(path, first); err != nil {
		t.Fatalf("first save failed: %v", err)
	}
	originalBytes, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read original vault: %v", err)
	}

	if err := SaveVault(path, second); err != nil {
		t.Fatalf("second save failed: %v", err)
	}

	backupBytes, err := os.ReadFile(path + ".bak")
	if err != nil {
		t.Fatalf("expected backup file: %v", err)
	}
	if !bytes.Equal(backupBytes, originalBytes) {
		t.Fatal("backup file does not contain previous vault contents")
	}
}
