package main

import (
	"fmt"
	"image"
	"os"

	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

var docStyle = lipgloss.NewStyle().Margin(1, 2)

type model struct {
	list          list.Model
	songs         []song
	highlighted   int
	playing       int
	cover         image.Image
	width, height int
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) View() tea.View {
	v := tea.NewView(docStyle.Render(m.list.View()))
	v.AltScreen = true
	return v
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
	case tea.WindowSizeMsg:
		h, v := docStyle.GetFrameSize()
		m.list.SetSize(msg.Width-h, msg.Height-v)
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func main() {
	items := []list.Item{
		song{title: "Song 1", artist: "artist 1", path: "path"},
	}

	m := model{list: list.New(items, list.NewDefaultDelegate(), 0, 0)}
	m.list.Title = "songs"
	p := tea.NewProgram(m)
	if _, err := p.Run(); err != nil {
		fmt.Println("error running program: ", err)
		os.Exit(1)
	}
}
