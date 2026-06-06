package ui

import (
	"fmt"
	"github.com/kiry163/pwm/internal/model"
	"io"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type listKeyMap struct {
	add      key.Binding
	edit     key.Binding
	delete   key.Binding
	copyPass key.Binding
	copyUser key.Binding
	copyBoth key.Binding
}

func newListKeyMap() *listKeyMap {
	return &listKeyMap{
		add: key.NewBinding(
			key.WithKeys("a"),
			key.WithHelp("a", "add"),
		),
		edit: key.NewBinding(
			key.WithKeys("enter"),
			key.WithHelp("enter", "edit"),
		),
		delete: key.NewBinding(
			key.WithKeys("d"),
			key.WithHelp("d", "delete"),
		),
		copyPass: key.NewBinding(
			key.WithKeys("c"),
			key.WithHelp("c", "copy pass"),
		),
		copyUser: key.NewBinding(
			key.WithKeys("u"),
			key.WithHelp("u", "copy user"),
		),
		copyBoth: key.NewBinding(
			key.WithKeys("b"),
			key.WithHelp("b", "copy both"),
		),
	}
}

type ListModel struct {
	list            list.Model
	keys            *listKeyMap
	pendingDeleteID string
}

type entryDelegate struct{}

func (d entryDelegate) Height() int                               { return 2 }
func (d entryDelegate) Spacing() int                              { return 1 }
func (d entryDelegate) Update(msg tea.Msg, m *list.Model) tea.Cmd { return nil }
func (d entryDelegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
	i, ok := listItem.(item)
	if !ok {
		return
	}

	// Styles
	var (
		titleStyl = lipgloss.NewStyle().PaddingLeft(1).Bold(true)
		descStyl  = lipgloss.NewStyle().PaddingLeft(1).Foreground(lipgloss.Color("240"))
		dateStyl  = lipgloss.NewStyle().PaddingRight(1).Foreground(lipgloss.Color("240"))
	)

	// Selected State
	if index == m.Index() {
		titleStyl = titleStyl.Foreground(lipgloss.Color("170"))
		descStyl = descStyl.Foreground(lipgloss.Color("252"))
		dateStyl = dateStyl.Foreground(lipgloss.Color("252"))

		// Indicator border
		titleStyl = titleStyl.Border(lipgloss.NormalBorder(), false, false, false, true).BorderForeground(lipgloss.Color("170")).PaddingLeft(0)
		descStyl = descStyl.Border(lipgloss.NormalBorder(), false, false, false, true).BorderForeground(lipgloss.Color("170")).PaddingLeft(0)
	} else {
		// Padding to match border width
		titleStyl = titleStyl.PaddingLeft(2)
		descStyl = descStyl.PaddingLeft(2)
	}

	// Content
	title := i.entry.SiteName
	date := i.entry.UpdatedAt.Format("2006-01-02 15:04:05")
	desc := i.Description()

	// Layout
	totalWidth := m.Width()
	if totalWidth <= 0 {
		totalWidth = 20
	}

	// Calculate Gap
	// We render styles separately to get dimensions, but we need raw widths for gap calc usually.
	// However, styles add padding.

	// Let's render first to see constraints.
	// Actually simpler:
	// Left part: Title
	// Right part: Date

	tStr := titleStyl.Render(title)
	dStr := dateStyl.Render(date)

	tW := lipgloss.Width(tStr)
	dW := lipgloss.Width(dStr)

	gap := totalWidth - tW - dW
	if gap < 0 {
		gap = 0
	}

	line1 := lipgloss.JoinHorizontal(lipgloss.Top,
		tStr,
		lipgloss.NewStyle().Width(gap).Render(""),
		dStr,
	)

	line2 := descStyl.Render(desc)

	fmt.Fprint(w, line1+"\n"+line2)
}

// item implements list.Item
type item struct {
	entry model.Entry
}

func (i item) Title() string { return i.entry.SiteName }

func (i item) Description() string {
	desc := i.entry.Username
	if i.entry.Note != "" {
		desc = fmt.Sprintf("%s  |  %s", i.entry.Username, i.entry.Note)
	}
	return desc
}

func (i item) FilterValue() string {
	return i.entry.SiteName + " " + i.entry.Username + " " + i.entry.Note
}

func NewListModel(entries []model.Entry, width, height int) ListModel {
	items := make([]list.Item, len(entries))
	for i, e := range entries {
		items[i] = item{entry: e}
	}

	keys := newListKeyMap()

	// Custom delegate
	d := entryDelegate{}

	h, v := docStyle.GetFrameSize()
	l := list.New(items, d, width-h, height-v)
	l.Title = "My Passwords"
	l.SetShowStatusBar(true)
	l.SetFilteringEnabled(true)

	// Inject custom keys into the help view
	l.AdditionalFullHelpKeys = func() []key.Binding {
		return []key.Binding{
			keys.add,
			keys.edit,
			keys.delete,
			keys.copyPass,
			keys.copyUser,
			keys.copyBoth,
		}
	}

	// Show a subset in short help
	l.AdditionalShortHelpKeys = func() []key.Binding {
		return []key.Binding{
			keys.add,
			keys.copyPass,
			keys.delete,
		}
	}

	return ListModel{
		list: l,
		keys: keys,
	}
}

func (m ListModel) Init() tea.Cmd {
	return nil
}

func (m ListModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		h, v := docStyle.GetFrameSize()
		m.list.SetWidth(msg.Width - h)
		m.list.SetHeight(msg.Height - v)

	case tea.KeyMsg:
		// Don't intercept keys if filtering
		if m.list.FilterState() == list.Filtering {
			break
		}

		switch {
		case key.Matches(msg, m.keys.add):
			m.pendingDeleteID = ""
			return m, func() tea.Msg { return EditEntryMsg{Entry: nil} }

		case key.Matches(msg, m.keys.edit):
			m.pendingDeleteID = ""
			if i, ok := m.list.SelectedItem().(item); ok {
				return m, func() tea.Msg { return EditEntryMsg{Entry: &i.entry} }
			}

		case key.Matches(msg, m.keys.delete):
			if i, ok := m.list.SelectedItem().(item); ok {
				if m.pendingDeleteID != i.entry.ID {
					m.pendingDeleteID = i.entry.ID
					return m, func() tea.Msg { return StatusMsg("Press d again to delete this entry.") }
				}
				m.pendingDeleteID = ""
				return m, func() tea.Msg { return EntryDeletedMsg{ID: i.entry.ID} }
			}

		case key.Matches(msg, m.keys.copyPass):
			m.pendingDeleteID = ""
			if i, ok := m.list.SelectedItem().(item); ok {
				return m, func() tea.Msg { return CopyToClipboardMsg{Text: i.entry.Password, Type: "password"} }
			}

		case key.Matches(msg, m.keys.copyUser):
			m.pendingDeleteID = ""
			if i, ok := m.list.SelectedItem().(item); ok {
				return m, func() tea.Msg { return CopyToClipboardMsg{Text: i.entry.Username, Type: "username"} }
			}

		case key.Matches(msg, m.keys.copyBoth):
			m.pendingDeleteID = ""
			if i, ok := m.list.SelectedItem().(item); ok {
				return m, func() tea.Msg {
					return CopyToClipboardMsg{
						Text: fmt.Sprintf("Username: %s\nPassword: %s", i.entry.Username, i.entry.Password),
						Type: "both",
					}
				}
			}

		case msg.String() == "ctrl+c":
			return m, tea.Quit
		}
	}

	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

var docStyle = lipgloss.NewStyle().Margin(1, 2)

func (m ListModel) View() string {
	return docStyle.Render(m.list.View())
}
