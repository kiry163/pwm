package ui

import (
	"errors"
	"strings"
	"testing"
)

func TestCopyToClipboardReportsWriteErrors(t *testing.T) {
	oldWrite := clipboardWriteAll
	clipboardWriteAll = func(string) error {
		return errors.New("clipboard unavailable")
	}
	defer func() {
		clipboardWriteAll = oldWrite
	}()

	model, cmd := NewAppModel(nil).Update(CopyToClipboardMsg{Text: "secret", Type: "password"})
	if cmd == nil {
		t.Fatal("expected status command")
	}
	msg := cmd()
	status, ok := msg.(StatusMsg)
	if !ok {
		t.Fatalf("expected StatusMsg, got %T from model %T", msg, model)
	}
	if !strings.Contains(string(status), "clipboard unavailable") {
		t.Fatalf("expected clipboard error in status, got %q", status)
	}
}
