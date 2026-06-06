package core

import (
	"github.com/kiry163/pwm/internal/model"
	"path/filepath"
	"testing"
	"time"
)

func TestServiceFlow(t *testing.T) {
	tmpDir := t.TempDir()
	vaultPath := filepath.Join(tmpDir, "test_vault.json")
	password := "strong_password"

	svc := NewService(vaultPath)

	// 1. Check exists (should be false)
	if svc.VaultExists() {
		t.Error("Vault should not exist yet")
	}

	// 2. Initialize
	if err := svc.InitializeVault(password); err != nil {
		t.Fatalf("Failed to initialize vault: %v", err)
	}

	if !svc.VaultExists() {
		t.Error("Vault should exist after initialization")
	}

	// 3. Unlock (empty)
	entries, salt, err := svc.UnlockVault(password)
	if err != nil {
		t.Fatalf("Failed to unlock vault: %v", err)
	}
	if len(entries) != 0 {
		t.Errorf("Expected 0 entries, got %d", len(entries))
	}
	if len(salt) != 32 {
		t.Errorf("Expected 32 byte salt, got %d", len(salt))
	}

	// 4. Add Entry and Save
	newEntry := model.Entry{
		ID:        "1",
		SiteName:  "Google",
		Username:  "user@gmail.com",
		Password:  "secret123",
		CreatedAt: time.Now(),
	}
	entries = append(entries, newEntry)

	if err := svc.SaveEntries(password, salt, entries); err != nil {
		t.Fatalf("Failed to save entries: %v", err)
	}

	// 5. Unlock again and verify
	loadedEntries, _, err := svc.UnlockVault(password)
	if err != nil {
		t.Fatalf("Failed to unlock vault after save: %v", err)
	}
	if len(loadedEntries) != 1 {
		t.Errorf("Expected 1 entry, got %d", len(loadedEntries))
	}
	if loadedEntries[0].SiteName != "Google" {
		t.Errorf("Expected SiteName Google, got %s", loadedEntries[0].SiteName)
	}

	// 6. Unlock with wrong password
	_, _, err = svc.UnlockVault("wrong_password")
	if err != ErrIncorrectPassword {
		t.Errorf("Expected ErrIncorrectPassword, got %v", err)
	}
}
