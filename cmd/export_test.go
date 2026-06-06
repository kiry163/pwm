package cmd

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCreateExportFileUsesOwnerOnlyPermissions(t *testing.T) {
	path := filepath.Join(t.TempDir(), "backup.csv")

	f, err := createExportFile(path)
	if err != nil {
		t.Fatalf("create export file: %v", err)
	}
	if err := f.Close(); err != nil {
		t.Fatalf("close export file: %v", err)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat export file: %v", err)
	}
	if got := info.Mode().Perm(); got != 0600 {
		t.Fatalf("mode = %o, want 0600", got)
	}
}

func TestCreateExportFileTightensExistingPermissions(t *testing.T) {
	path := filepath.Join(t.TempDir(), "backup.csv")
	if err := os.WriteFile(path, []byte("old"), 0644); err != nil {
		t.Fatalf("create existing file: %v", err)
	}

	f, err := createExportFile(path)
	if err != nil {
		t.Fatalf("create export file: %v", err)
	}
	if err := f.Close(); err != nil {
		t.Fatalf("close export file: %v", err)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat export file: %v", err)
	}
	if got := info.Mode().Perm(); got != 0600 {
		t.Fatalf("mode = %o, want 0600", got)
	}
}
