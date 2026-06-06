package ui

import (
	"github.com/kiry163/pwm/internal/model"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func runListKey(m ListModel, key string) (ListModel, tea.Msg) {
	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)})
	next := updated.(ListModel)
	if cmd == nil {
		return next, nil
	}
	return next, cmd()
}

func TestDeleteRequiresConfirmation(t *testing.T) {
	m := NewListModel([]model.Entry{{ID: "entry-1", SiteName: "GitHub"}}, 80, 24)

	m, msg := runListKey(m, "d")
	if _, ok := msg.(EntryDeletedMsg); ok {
		t.Fatal("first delete key should request confirmation, not delete")
	}
	status, ok := msg.(StatusMsg)
	if !ok {
		t.Fatalf("expected status confirmation message, got %T", msg)
	}
	if string(status) == "" {
		t.Fatal("expected non-empty confirmation message")
	}

	_, msg = runListKey(m, "d")
	deleted, ok := msg.(EntryDeletedMsg)
	if !ok {
		t.Fatalf("second delete key should delete, got %T", msg)
	}
	if deleted.ID != "entry-1" {
		t.Fatalf("deleted ID = %q, want entry-1", deleted.ID)
	}
}
