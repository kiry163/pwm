package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type LoginModel struct {
	textInput textinput.Model
	err       error
}

func NewLoginModel() LoginModel {

	ti := textinput.New()
	ti.Placeholder = "Enter Master Password"
	ti.Focus()
	ti.CharLimit = 156
	ti.Width = 30
	ti.EchoMode = textinput.EchoPassword

	return LoginModel{
		textInput: ti,
	}
}

func (m LoginModel) Init() tea.Cmd {
	return textinput.Blink
}

func (m LoginModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyEnter:
			val := m.textInput.Value()
			if strings.TrimSpace(val) != "" {
				return m, func() tea.Msg {
					return LoginAttemptMsg{Password: val}
				}
			}
		case tea.KeyCtrlC, tea.KeyEsc:
			return m, tea.Quit
		}

	case LoginErrorMsg:
		m.err = msg.Err
		m.textInput.SetValue("")
	}

	m.textInput, cmd = m.textInput.Update(msg)
	return m, cmd
}

var (
	titleStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("205")).Bold(true).MarginBottom(1)
	errStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("196")).MarginTop(1)
)

func (m LoginModel) View() string {
	var s strings.Builder

	s.WriteString(titleStyle.Render("Welcome to PWM"))
	s.WriteString("\n\n")
	s.WriteString("Please enter your master password to unlock or create your vault.\n\n")
	s.WriteString(m.textInput.View())

	if m.err != nil {
		s.WriteString("\n")
		s.WriteString(errStyle.Render(fmt.Sprintf("Error: %v", m.err)))
	}

	return lipgloss.Place(
		80, 20,
		lipgloss.Center, lipgloss.Center,
		s.String(),
	)
}
