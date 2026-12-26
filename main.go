package main

import (
	"fmt"
	"image"
	"io/fs"
	"os"
	"path/filepath"

	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/dhowden/tag"
)

var docStyle = lipgloss.NewStyle().Margin(1, 2)

type model struct {
	list          list.Model
	songs         []song
	highlighted   int
	playing       int
	cover         image.Image
	width, height int
	err           error
}

type songMsg struct {
	songs []song
	err   error
}

func loadSongs(dir string) ([]song, error) {
	var songs []song
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		metadata, err := tag.ReadFrom(f)
		if err != nil {
			return err
		}
		s := song{path: path, title: "Unknown", artist: "Unknown"}
		if t := metadata.Title(); t != "" {
			s.title = t
		}
		if t := metadata.Artist(); t != "" {
			s.artist = t
		}
		println(s.title, s.artist, s.path)
		songs = append(songs, s)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return songs, nil
}

func load() tea.Msg {
	// read the config file
	cfg, err := loadConfig()
	if err != nil {
		return songMsg{err: err}
	}
	// reading all songs and their metadata
	songs, err := loadSongs(cfg.Dirs[0])
	if err != nil {
		return songMsg{err: err}
	}
	return songMsg{songs: songs, err: nil}
}

func (m model) Init() tea.Cmd {
	return load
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
	case songMsg:
		m.songs, m.err = msg.songs, msg.err
		items := make([]list.Item, len(msg.songs))
		for i, s := range msg.songs {
			items[i] = s
		}
		return m, m.list.SetItems(items)
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func main() {
	l := list.New(nil, list.NewDefaultDelegate(), 0, 0)
	m := model{list: l, playing: -1}
	if _, err := tea.NewProgram(m).Run(); err != nil {
		fmt.Println("error: ", err)
		os.Exit(1)
	}
}
