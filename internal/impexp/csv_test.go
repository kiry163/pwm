package impexp

import (
	"errors"
	"strings"
	"testing"
)

type flushFailWriter struct{}

func (flushFailWriter) Write(p []byte) (int, error) {
	return 0, errors.New("flush failed")
}

func TestImportCSVRejectsUnexpectedHeader(t *testing.T) {
	csvData := "name,url,username,password,note,created_at\nGitHub,https://github.com,dev,secret,,2026-01-01T00:00:00Z\n"

	_, err := ImportCSV(strings.NewReader(csvData))
	if err == nil {
		t.Fatal("expected header validation error")
	}
	if !strings.Contains(err.Error(), "header") {
		t.Fatalf("expected header error, got %v", err)
	}
}

func TestImportCSVRejectsMissingRequiredFields(t *testing.T) {
	csvData := "site_name,url,username,password,note,created_at\nGitHub,https://github.com,dev,,work,2026-01-01T00:00:00Z\n"

	_, err := ImportCSV(strings.NewReader(csvData))
	if err == nil {
		t.Fatal("expected required field validation error")
	}
	if !strings.Contains(err.Error(), "line 2") || !strings.Contains(err.Error(), "password") {
		t.Fatalf("expected line-numbered password error, got %v", err)
	}
}

func TestExportCSVReturnsFlushErrors(t *testing.T) {
	err := ExportCSV(flushFailWriter{}, nil)
	if err == nil {
		t.Fatal("expected flush error")
	}
}
