package main

import (
	"fmt"
	"github.com/charmbracelet/bubbles/paginator"
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const (
	listView int = iota
	titleView
	bodyView
)

var (
	perPage      = 5
	headingStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FAFAFA")).
			Background(lipgloss.Color("#7D56f4")).
			Align(lipgloss.Center).
			MarginBottom(1)

	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#7D56F4")).
			Background(lipgloss.Color("#1F2937"))

	sectionStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#A78BFA")).
			Align(lipgloss.Center).
			MarginTop(1).
			MarginBottom(1)

	cursorStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#7D56F4"))
)

type note struct {
	title       string
	description string
}

type model struct {
	state        int
	notes        []note
	currentIndex int
	draftNote    note
	isEditing    bool
	textInput    textinput.Model
	textArea     textarea.Model
	paginator    paginator.Model
}

func NewModel() model {
	p := paginator.New()
	p.Type = paginator.Arabic
	p.PerPage = perPage
	m := model{
		state: listView,
		notes: []note{
			{
				title:       "first note",
				description: "first desc",
			},
			{
				title:       "second note",
				description: "second desc",
			},
			{
				title:       "third note",
				description: "third desc",
			},
		},
		textInput: textinput.New(),
		textArea:  textarea.New(),
		paginator: p,
	}

	m.paginator.SetTotalPages(totalPages(len(m.notes)))
	return m
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var (
		cmd  tea.Cmd
		cmds []tea.Cmd
	)

	switch msg := msg.(type) {
	case tea.KeyMsg:
		key := msg.String()
		switch m.state {
		case listView:

			m.paginator, cmd = m.paginator.Update(msg)
			cmds = append(cmds, cmd)

			switch key {
			case "n":
				m.textInput.SetValue("")
				m.textInput.Focus()
				m.textInput.CursorEnd()
				m.draftNote = note{}
				m.isEditing = false
				m.state = titleView
			case "up", "k":
				if m.currentIndex > 0 {
					m.currentIndex--
					m.paginator.Page = m.currentIndex / m.paginator.PerPage
				}
			case "down", "j":
				if m.currentIndex < len(m.notes)-1 {
					m.currentIndex++
					m.paginator.Page = m.currentIndex / m.paginator.PerPage
				}
			case "enter", " ":
				m.draftNote = m.notes[m.currentIndex]
				m.textArea.SetValue(m.draftNote.description)
				m.textArea.Focus()
				m.textArea.CursorEnd()
				m.isEditing = true
				m.state = bodyView
			case "esc":
				m.state = listView
			case "ctrl+c", "q":
				return m, tea.Quit
			}

		case titleView:

			m.textInput, cmd = m.textInput.Update(msg)
			cmds = append(cmds, cmd)

			switch key {
			case "ctrl+s":
				title := m.textInput.Value()
				if title != "" {
					m.draftNote.title = title

					m.textArea.SetValue("")
					m.textArea.Focus()
					m.textArea.CursorEnd()

					m.state = bodyView

				}
			case "esc":
				m.state = listView
			case "ctrl+c", "q":
				return m, tea.Quit
			}
		case bodyView:

			m.textArea, cmd = m.textArea.Update(msg)
			cmds = append(cmds, cmd)

			switch key {
			case "ctrl+s":
				desc := m.textArea.Value()
				if desc != "" {
					m.draftNote.description = desc
					if m.isEditing {
						m.notes[m.currentIndex] = m.draftNote
					} else {
						m.notes = append(m.notes, m.draftNote)
						m.currentIndex = len(m.notes) - 1
					}
					m.paginator.SetTotalPages(totalPages(len(m.notes)))
					m.paginator.Page = m.currentIndex / m.paginator.PerPage
					m.state = listView
				}
			case "esc":
				m.state = listView
			case "ctrl+c", "q":
				return m, tea.Quit
			}
		}

	}
	return m, tea.Batch(cmds...)
}

func (m model) View() string {
	s := headingStyle.Render("NOTES APP")
	switch m.state {

	case listView:
		start, end := m.paginator.GetSliceBounds(len(m.notes))
		for i, note := range m.notes[start:end] {
			cursor := ""
			title := note.title
			if m.currentIndex == start+i {
				cursor = cursorStyle.Render(">")
				title = titleStyle.Render(title)
			}

			s += fmt.Sprintf("\n%s %s \n\n", cursor, title)
		}

		s += m.paginator.View() + "\n\n"
		s += "\nPress ↑/k : Move Up  ↓/j : Move down h/l ←/→ Page  Enter/Space:BodyView  Exit : CTRL+C/q to exit\n"

	case bodyView:
		s += sectionStyle.Render("Note Description")
		s += "\n\n"
		s += m.textArea.View() + "\n\n"

		s += "\nPress CTRL+S : Save Esc:Back  Exit : CTRL+C/q to exit\n"

	case titleView:
		s += sectionStyle.Render("Note title")
		s += "\n\n"
		s += m.textInput.View() + "\n\n"
		s += "\nPress CTRL+S : Save Title Esc:Back  Exit : CTRL+C/q to exit\n"
	}
	return s
}

func totalPages(notes int) int {
	if notes == 0 {
		return 1
	}
	return (notes + perPage - 1) / perPage
}

func main() {
	p := tea.NewProgram(NewModel())
	if _, err := p.Run(); err != nil {
		fmt.Println("Error", err)
		return
	}
}
