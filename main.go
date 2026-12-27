package main

import (
	"bytes"
	"fmt"
	"image"
	"image/draw"
	_ "image/jpeg"
	_ "image/png"
	"io"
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
	queue         Queue
	cover         image.Image
	coverPath     string
	width, height int
	player        *Player
	err           error
}

type songMsg struct {
	songs []Song
	err   error
}

type songEndedMsg struct{}

func loadSongs(dir string) ([]Song, error) {
	var songs []Song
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
		s := Song{path: path, title: "Unknown", artist: "Unknown"}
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

func (m *model) playCurrent() {
	if s, ok := m.queue.Current(); ok {
		m.err = m.player.Play(s.path)
		m.list.SetDelegate(delegate{list.NewDefaultDelegate(), s.path})
	}
}
func readCover(path string) image.Image {
	// open file
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	if metadata, err := tag.ReadFrom(f); err == nil && metadata.Picture() != nil {
		if img, _, err := image.Decode(bytes.NewReader(metadata.Picture().Data)); err == nil {
			return img
		}
	}
	err = f.Close()
	if err != nil {
		return nil
	}
	blank := image.NewRGBA(image.Rect(0, 0, 400, 400))
	draw.Draw(blank, blank.Rect.Bounds(), image.White, image.Point{}, draw.Src)
	return blank
}

func (m model) imageWidth() int {
	h, v := docStyle.GetFrameSize()
	// font being almost twice in height than width
	return max(min((m.width-h)/2, (m.height-v)*2), 0)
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
	w := m.imageWidth()
	v := tea.NewView(docStyle.PaddingLeft(w).Render(m.list.View()))
	v.AltScreen = true
	v.Images = []tea.Image{{
		Image:  m.cover,
		X:      docStyle.GetMarginLeft(),
		Y:      docStyle.GetMarginTop(),
		Width:  w,
		Height: w / 2,
	}}
	return v
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var set tea.Cmd
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
		if msg.String() == "enter" && m.list.FilterState() != list.Filtering && m.list.SelectedItem() != nil {
			m.queue.Play(m.list.GlobalIndex())
			m.playCurrent()
		}
		if msg.String() == "space" && m.list.FilterState() != list.Filtering {
			m.err = m.player.TogglePause()
		}
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		h, v := docStyle.GetFrameSize()
		m.list.SetSize(msg.Width-h-m.imageWidth(), msg.Height-v)
	case songMsg:
		m.err = msg.err
		if msg.err != nil {
			m.list.Title = msg.err.Error()
		}
		m.queue.Load(msg.songs)
		items := make([]list.Item, len(msg.songs))
		for i, s := range msg.songs {
			items[i] = s
		}
		return m, m.list.SetItems(items)
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)

	if s, ok := m.list.SelectedItem().(Song); ok && s.path != m.coverPath {
		m.coverPath = s.path
		m.cover = readCover(s.path)
	}
	return m, tea.Batch(set, cmd)
}

type delegate struct {
	list.DefaultDelegate
	playing string
}

func (d delegate) Render(w io.Writer, m list.Model, idx int, item list.Item) {
	if s, ok := item.(Song); ok && s.path == d.playing {
		s.artist = "> playing" + s.artist
		item = s
	}
	d.DefaultDelegate.Render(w, m, idx, item)
}

func main() {
	player, err := NewPlayer()
	if err != nil {
		fmt.Println("error: ", err)
		os.Exit(1)
	}
	l := list.New(nil, list.NewDefaultDelegate(), 0, 0)
	p := tea.NewProgram(model{list: l, player: player})
	go player.Listen(func() { p.Send(songEndedMsg{}) })
	_, err = p.Run()
	if err != nil {
		fmt.Println("error: ", err)
	}
	err = player.Close()
	if err != nil {
		fmt.Println("error: ", err)
	}
	if err != nil {
		fmt.Println("error: ", err)
		os.Exit(1)
	}
}
