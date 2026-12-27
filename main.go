package main

import (
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"os"

	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

var docStyle = lipgloss.NewStyle().Margin(1, 2)

type model struct {
	list          list.Model
	queue         Queue
	player        *Player
	cover         image.Image
	coverPath     string
	width, height int
}

type songMsg struct {
	songs []Song
	err   error
}

type coverMsg struct {
	path  string
	cover image.Image
}

type songEndedMsg struct{}

func initialModel(p *Player) model {
	l := list.New(nil, list.NewDefaultDelegate(), 0, 0)
	l.Title = "loading..."
	return model{list: l, player: p}
}

func (m *model) playCurrent() {
	if s, ok := m.queue.Current(); ok {
		m.player.Play(s.path)
		m.list.SetDelegate(delegate{list.NewDefaultDelegate(), s.path})
	}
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
	songs, err := LoadSongs(cfg.Dirs[0])
	return songMsg{songs: songs, err: err}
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
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		if next, cmd, handled := m.handleKeyPresses(msg.String()); handled {
			return next, cmd
		}
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		h, v := docStyle.GetFrameSize()
		m.list.SetSize(msg.Width-h-m.imageWidth(), msg.Height-v)
	case songMsg:
		return m.setSongs(msg)
	case songEndedMsg:
		return m.playNext()
	case coverMsg:
		return m.setCover(msg)
	}
	return m.updateList(msg)
}

func (m model) handleKeyPresses(key string) (model, tea.Cmd, bool) {
	if key == "ctrl+c" {
		return m, tea.Quit, true
	}
	if m.list.FilterState() == list.Filtering {
		return m, nil, false
	}
	switch key {
	case "enter":
		if m.list.SelectedItem() != nil {
			m.queue.Play(m.list.GlobalIndex())
			m.Play()
		}
		return m, nil, true
	case "space":
		fmt.Println(m.player.TogglePause())
		return m, nil, true
	}
	return m, nil, false
}

func (m model) setSongs(msg songMsg) (model, tea.Cmd) {
	m.list.Title = "Songs"
	fmt.Println(msg.err)
	m.queue.Load(msg.songs)
	items := make([]list.Item, len(msg.songs))
	for i, song := range msg.songs {
		items[i] = song
	}
	set := m.list.SetItems(items)
	cover := m.loadCover()
	return m, tea.Batch(set, cover)
}

func (m model) updateList(msg tea.Msg) (model, tea.Cmd) {
	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	cover := m.loadCover()
	return m, tea.Batch(cmd, cover)
}

func (m *model) loadCover() tea.Cmd {
	song, ok := m.list.SelectedItem().(Song)
	if !ok || song.path == m.coverPath {
		return nil
	}
	m.coverPath = song.path
	return func() tea.Msg {
		return coverMsg{path: song.path, cover: ReadCover(song.path)}
	}
}

func (m model) setCover(msg coverMsg) (model, tea.Cmd) {
	if msg.path == m.coverPath {
		m.cover = msg.cover
	}
	return m, nil
}
func (m *model) Play() {
	song, ok := m.queue.Current()
	if !ok {
		return
	}
	fmt.Println(m.player.Play(song.path))
	m.list.SetDelegate(delegate{list.NewDefaultDelegate(), song.path})
}

func (m model) playNext() (model, tea.Cmd) {
	if m.queue.pos >= 0 && m.queue.pos < len(m.queue.songs)-1 {
		m.queue.Step(STEP_DELTA_ONE)
		m.playNext()
	}
	return m, nil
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
	p := tea.NewProgram(initialModel(player))
	go player.Listen(func() { p.Send(songEndedMsg{}) })
	_, err = p.Run()
	if err != nil {
		fmt.Println("error: ", err)
	}
	err = player.Close()
	if err != nil {
		fmt.Println("error: ", err)
		os.Exit(1)
	}
}
