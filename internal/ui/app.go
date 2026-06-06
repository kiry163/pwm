package ui

import (
	"encoding/hex"
	"fmt"
	"github.com/kiry163/pwm/internal/core"
	"github.com/kiry163/pwm/internal/crypto"
	"github.com/kiry163/pwm/internal/model"
	"time"

	"github.com/atotto/clipboard"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var clipboardWriteAll = clipboard.WriteAll

type SessionState int

const (
	StateLogin SessionState = iota
	StateList
	StateEditor
)

type AppModel struct {
	state   SessionState
	service *core.Service

	// Child models
	loginModel  tea.Model
	listModel   tea.Model
	editorModel tea.Model

	// Shared State
	entries    []model.Entry
	salt       []byte
	masterPass string
	width      int
	height     int

	message string // Status message
}

func NewAppModel(service *core.Service) AppModel {
	return AppModel{
		state:      StateLogin,
		service:    service,
		loginModel: NewLoginModel(),
	}
}

func (m AppModel) Init() tea.Cmd {
	return m.loginModel.Init()
}

func (m AppModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		// Propagate size
		if m.loginModel != nil {
			var c tea.Cmd
			m.loginModel, c = m.loginModel.Update(msg)
			cmd = tea.Batch(cmd, c)
		}
		if m.listModel != nil {
			var c tea.Cmd
			m.listModel, c = m.listModel.Update(msg)
			cmd = tea.Batch(cmd, c)
		}
		if m.editorModel != nil {
			var c tea.Cmd
			m.editorModel, c = m.editorModel.Update(msg)
			cmd = tea.Batch(cmd, c)
		}

	case AuthenticationMsg:
		m.masterPass = msg.Password
		m.entries = msg.Entries
		m.salt = msg.Salt
		m.state = StateList
		m.listModel = NewListModel(m.entries, m.width, m.height)
		return m, m.listModel.Init()

	case LoginAttemptMsg:
		return m, func() tea.Msg {
			if !m.service.VaultExists() {
				err := m.service.InitializeVault(msg.Password)
				if err != nil {
					return LoginErrorMsg{Err: err}
				}
			}
			entries, salt, err := m.service.UnlockVault(msg.Password)
			if err != nil {
				return LoginErrorMsg{Err: err}
			}
			return AuthenticationMsg{
				Password: msg.Password,
				Entries:  entries,
				Salt:     salt,
			}
		}

	case LoginErrorMsg:
		if m.state == StateLogin {
			var c tea.Cmd
			m.loginModel, c = m.loginModel.Update(msg)
			cmd = tea.Batch(cmd, c)
		}

	case EditEntryMsg:
		m.state = StateEditor
		m.editorModel = NewEditorModel(msg.Entry)
		return m, m.editorModel.Init()

	case EditorCancelMsg:
		m.state = StateList
		return m, nil

	case EditorSubmitMsg:
		// Save logic
		if msg.ID == "" {
			// New Entry
			idBytes, _ := crypto.GenerateRandomBytes(8)
			msg.ID = hex.EncodeToString(idBytes)
			msg.Created = time.Now()

			entry := model.Entry{
				ID: msg.ID, SiteName: msg.SiteName, URL: msg.URL,
				Username: msg.Username, Password: msg.Password, Note: msg.Note,
				CreatedAt: msg.Created, UpdatedAt: time.Now(),
			}
			m.entries = append(m.entries, entry)
		} else {
			// Update Entry
			for i, e := range m.entries {
				if e.ID == msg.ID {
					m.entries[i].SiteName = msg.SiteName
					m.entries[i].URL = msg.URL
					m.entries[i].Username = msg.Username
					m.entries[i].Password = msg.Password
					m.entries[i].Note = msg.Note
					m.entries[i].UpdatedAt = time.Now()
					break
				}
			}
		}
		// Persist
		if err := m.service.SaveEntries(m.masterPass, m.salt, m.entries); err != nil {
			return m, func() tea.Msg { return StatusMsg(fmt.Sprintf("Error saving: %v", err)) }
		}

		m.state = StateList
		m.listModel = NewListModel(m.entries, m.width, m.height)
		return m, func() tea.Msg { return StatusMsg("Entry saved!") }

	case EntryDeletedMsg:
		newEntries := []model.Entry{}
		for _, e := range m.entries {
			if e.ID != msg.ID {
				newEntries = append(newEntries, e)
			}
		}
		m.entries = newEntries
		if err := m.service.SaveEntries(m.masterPass, m.salt, m.entries); err != nil {
			return m, func() tea.Msg { return StatusMsg(fmt.Sprintf("Error deleting: %v", err)) }
		}
		m.listModel = NewListModel(m.entries, m.width, m.height)
		return m, func() tea.Msg { return StatusMsg("Entry deleted.") }

	case CopyToClipboardMsg:
		if err := clipboardWriteAll(msg.Text); err != nil {
			return m, func() tea.Msg { return StatusMsg(fmt.Sprintf("Error copying %s: %v", msg.Type, err)) }
		}
		return m, func() tea.Msg { return StatusMsg(fmt.Sprintf("Copied %s to clipboard!", msg.Type)) }

	case StatusMsg:
		m.message = string(msg)
		// Clear after 2 seconds
		return m, tea.Tick(time.Second*2, func(t time.Time) tea.Msg {
			return ClearStatusMsg{}
		})

	case ClearStatusMsg:
		m.message = ""
	}

	// Delegate
	switch m.state {
	case StateLogin:
		newLogin, newCmd := m.loginModel.Update(msg)
		m.loginModel = newLogin
		cmd = tea.Batch(cmd, newCmd)
	case StateList:
		newList, newCmd := m.listModel.Update(msg)
		m.listModel = newList
		cmd = tea.Batch(cmd, newCmd)
	case StateEditor:
		newEditor, newCmd := m.editorModel.Update(msg)
		m.editorModel = newEditor
		cmd = tea.Batch(cmd, newCmd)
	}

	return m, cmd
}

var statusStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("205")).Padding(0, 1)

func (m AppModel) View() string {
	var content string
	switch m.state {
	case StateLogin:
		content = m.loginModel.View()
	case StateList:
		content = m.listModel.View()
	case StateEditor:
		content = m.editorModel.View()
	default:
		content = "Unknown State"
	}

	// Append status message if exists
	if m.message != "" {
		content += "\n" + statusStyle.Render(m.message)
	}
	return content
}
