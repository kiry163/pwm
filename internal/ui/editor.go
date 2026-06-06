package ui

import (
	"github.com/kiry163/pwm/internal/model"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type EditorModel struct {
	inputs      []textinput.Model
	focusedIdx  int
	entryID     string // If empty, we are creating a new entry
	createdTime time.Time
	err         string
}

const (
	inputSiteName = iota
	inputURL
	inputUsername
	inputPassword
	inputNote
)

func NewEditorModel(e *model.Entry) EditorModel {
	inputs := make([]textinput.Model, 5)

	var t textinput.Model
	for i := range inputs {
		t = textinput.New()
		t.CharLimit = 64

		switch i {
		case inputSiteName:
			t.Placeholder = "Site Name (e.g. Google)"
			t.Focus()
			t.Prompt = "Site Name: "
		case inputURL:
			t.Placeholder = "URL (e.g. https://google.com)"
			t.Prompt = "URL: "
		case inputUsername:
			t.Placeholder = "Username"
			t.Prompt = "Username: "
		case inputPassword:
			t.Placeholder = "Password"
			t.Prompt = "Password: "
			t.EchoMode = textinput.EchoPassword
		case inputNote:
			t.Placeholder = "Notes"
			t.Prompt = "Note: "
			t.CharLimit = 256
		}
		inputs[i] = t
	}

	m := EditorModel{
		inputs:     inputs,
		focusedIdx: 0,
	}

	if e != nil {
		m.entryID = e.ID
		m.createdTime = e.CreatedAt
		m.inputs[inputSiteName].SetValue(e.SiteName)
		m.inputs[inputURL].SetValue(e.URL)
		m.inputs[inputUsername].SetValue(e.Username)
		m.inputs[inputPassword].SetValue(e.Password)
		m.inputs[inputNote].SetValue(e.Note)
	}

	return m
}

func (m EditorModel) Init() tea.Cmd {
	return textinput.Blink
}

func (m EditorModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd = make([]tea.Cmd, len(m.inputs))

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyTab:
			m.focusedIdx++
			if m.focusedIdx >= len(m.inputs) {
				m.focusedIdx = 0
			}
			m.focus()
			return m, nil

		case tea.KeyShiftTab:
			m.focusedIdx--
			if m.focusedIdx < 0 {
				m.focusedIdx = len(m.inputs) - 1
			}
			m.focus()
			return m, nil

		case tea.KeyEnter:
			if m.focusedIdx == len(m.inputs)-1 {
				// Validate required fields
				username := m.inputs[inputUsername].Value()
				password := m.inputs[inputPassword].Value()
				note := m.inputs[inputNote].Value()

				if strings.TrimSpace(username) == "" || strings.TrimSpace(password) == "" || strings.TrimSpace(note) == "" {
					m.err = "Username, Password, and Note are required!"
					return m, nil
				}

				// Submit form
				return m, func() tea.Msg {
					return EditorSubmitMsg{
						ID:       m.entryID,
						SiteName: m.inputs[inputSiteName].Value(),
						URL:      m.inputs[inputURL].Value(),
						Username: username,
						Password: password,
						Note:     note,
						Created:  m.createdTime,
					}
				}
			}
			// Move to next field
			m.focusedIdx++
			m.focus()
			return m, nil

		case tea.KeyEsc:
			return m, func() tea.Msg { return EditorCancelMsg{} }
		}
	}

	for i := range m.inputs {
		m.inputs[i], cmds[i] = m.inputs[i].Update(msg)
	}

	return m, tea.Batch(cmds...)
}

func (m *EditorModel) focus() {
	for i := 0; i < len(m.inputs); i++ {
		if i == m.focusedIdx {
			m.inputs[i].Focus()
			m.inputs[i].PromptStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))
			m.inputs[i].TextStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))
		} else {
			m.inputs[i].Blur()
			m.inputs[i].PromptStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
			m.inputs[i].TextStyle = lipgloss.NewStyle()
		}
	}
}

func (m EditorModel) View() string {
	var s strings.Builder
	s.WriteString("Edit Entry\n\n")

	for i := range m.inputs {
		s.WriteString(m.inputs[i].View())
		s.WriteString("\n")
	}

	if m.err != "" {
		s.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("196")).Render("\n"+m.err) + "\n")
	}

	s.WriteString("\n(Tab to navigate, Enter on last field to save, Esc to cancel)")

	return lipgloss.Place(
		80,
		20,
		lipgloss.Center,
		lipgloss.Center,
		s.String(),
	)
}
