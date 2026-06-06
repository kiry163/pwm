package ui

import (
	"github.com/kiry163/pwm/internal/model"
	"time"
)

// Messages

type LoginAttemptMsg struct {
	Password string
}

type AuthenticationMsg struct {
	Password string
	Entries  []model.Entry
	Salt     []byte
}

type LoginErrorMsg struct {
	Err error
}

type EditEntryMsg struct {
	Entry *model.Entry
}

type EditorSubmitMsg struct {
	ID       string
	SiteName string
	URL      string
	Username string
	Password string
	Note     string
	Created  time.Time
}

type EditorCancelMsg struct{}

type EntryDeletedMsg struct {
	ID string
}

type CopyToClipboardMsg struct {
	Text string
	Type string // "username", "password", "both"
}

type StatusMsg string

type ClearStatusMsg struct{}
