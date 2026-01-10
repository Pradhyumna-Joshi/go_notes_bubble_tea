package main

import (
	"fmt"
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

const (
	listView int = iota
	titleView
	bodyView
)

type note struct {
	id          int
	title       string
	description string
}

type model struct {
	state        int
	notes        []note
	currentIndex int
	currentNote  note
	count        int
	textInput    textinput.Model
	textArea     textarea.Model
}

func NewModel() model {
	return model{
		state: listView,
		notes: []note{
			{
				id:          0,
				title:       "first note",
				description: "first desc",
			},
			{
				id:          1,
				title:       "second note",
				description: "second desc",
			},
			{
				id:          2,
				title:       "third note",
				description: "third desc",
			},
		},
		textInput: textinput.New(),
		textArea:  textarea.New(),
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var (
		cmd  tea.Cmd
		cmds []tea.Cmd
	)
	m.textInput, cmd = m.textInput.Update(msg)
	cmds = append(cmds, cmd)

	m.textArea, cmd = m.textArea.Update(msg)
	cmds = append(cmds, cmd)

	switch msg := msg.(type) {
	case tea.KeyMsg:
		key := msg.String()
		switch m.state {
		case listView:
			switch key {
			case "n":
				m.textInput.SetValue("")
				m.textInput.Focus()
				m.textInput.CursorEnd()
				m.currentNote = note{}
				m.currentIndex = -1
				m.state = titleView
			case "up", "k":
				if m.currentIndex > 0 {
					m.currentIndex--
				}
			case "down", "j":
				if m.currentIndex < len(m.notes)-1 {
					m.currentIndex++
				}
			case "enter", " ":
				m.currentNote = m.notes[m.currentIndex]
				m.textArea.SetValue(m.currentNote.description)
				m.textArea.Focus()
				m.textArea.CursorEnd()
				m.state = bodyView
			case "esc":
				m.state = listView
			case "ctrl+c", "q":
				return m, tea.Quit
			}

		case titleView:
			switch key {
			case "enter":
				title := m.textInput.Value()
				if title != "" {
					m.currentNote.title = title

					m.textArea.SetValue("")
					m.textArea.Focus()
					m.textArea.CursorEnd()

					m.state = bodyView

				}
			case "ctrl+c", "q":
				return m, tea.Quit
			}
		case bodyView:
			switch key {
			case "enter":
				desc := m.textArea.Value()
				if desc != "" {
					m.currentNote.description = desc
					if m.currentNote.id == m.currentIndex {
						for index, note := range m.notes {
							if note.id == m.currentNote.id {
								m.notes = append(m.notes[:index], m.notes[index+1:]...)
								break
							}
						}
					}
					if m.currentIndex == 0 {
						m.currentNote.id = m.count
						m.count++
					}
					m.notes = append(m.notes, m.currentNote)
					m.currentIndex = m.currentNote.id
					m.state = listView
				}
			case "ctrl+c", "q":
				return m, tea.Quit
			}
		}

	}
	return m, tea.Batch(cmds...)
}

func (m model) View() string {
	s := "\nNOTES APP\n"
	switch m.state {

	case listView:
		for i, note := range m.notes {
			cursor := ""

			if m.currentIndex == i {
				cursor = ">"
			}
			s += fmt.Sprintf("\n%s %s\n %s\n\n", cursor, note.title, note.description)
		}

	case bodyView:
		s += "Note Description" + "\n\n"
		s += m.textArea.View() + "\n\n"

	case titleView:
		s += "Note title \n\n"
		s += m.textInput.View() + "\n\n"
	}

	s += "\nPress ↑/k : Move Up  ↓/j : Move down  Enter/Space:BodyView  Esc:back  Exit : CTRL+C/q to exit\n"

	return s
}

func main() {
	p := tea.NewProgram(NewModel())
	if _, err := p.Run(); err != nil {
		fmt.Println("Error", err)
		return
	}
}
