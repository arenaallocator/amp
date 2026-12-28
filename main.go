package main

import (
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"os"
	"strings"
	"time"

	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

var (
	docStyle  = lipgloss.NewStyle().Margin(1, 2)
	listStyle = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("240")).Padding(0, 1)
)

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

type coverDueMsg struct {
	path string
}

type songEndedMsg struct{}

func initialModel(p *Player) model {
	l := list.New(nil, newDelegate(), 0, 0)
	l.Title = "loading..."
	return model{list: l, player: p}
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

func (m model) layout() (coverCols, CoverRow, boxRows, listCols int) {
	h, v := docStyle.GetFrameSize()
	width := m.width - h
	boxRows = max(m.height-v, 0)
	// put cover inside a border and since its a square, it about twice as tall as it is wide
	coverRows := max(min(boxRows-2, (width/2-2)/2), 0)
	coverCols = 2 * coverRows
	// -2 for gap between cover and box
	listCols = max(width-(coverCols+2)-2, 0)
	return coverCols, coverRows, boxRows, listCols
}

func (m model) View() tea.View {
	cols, rows, boxRows, listCols := m.layout()
	cover := listStyle.Padding(0).Width(cols + 2).Height(boxRows).Render("")
	songs := listStyle.Width(listCols).Height(boxRows).Render(m.list.View())
	gap := strings.Repeat(" ", 2)
	v := tea.NewView(docStyle.Render(lipgloss.JoinHorizontal(lipgloss.Top, cover, gap, songs)))
	v.AltScreen = true
	v.Images = []tea.Image{{
		Image:  m.cover,
		X:      docStyle.GetMarginLeft() + 1,
		Y:      docStyle.GetMarginTop() + 1 + (boxRows-2-rows)/2,
		Width:  cols,
		Height: rows,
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
		_, _, boxRows, listCols := m.layout()
		bh, bv := listStyle.GetFrameSize()
		// total width - cover image width - 1(extra) - border
		m.list.SetSize(max(listCols-bh, 0), max(boxRows-bv, 0))
	case songMsg:
		return m.setSongs(msg)
	case coverDueMsg:
		return m, m.fetchCover(msg.path)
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
		_ = m.player.TogglePause()
		return m, nil, true
	}
	return m, nil, false
}

func (m model) setSongs(msg songMsg) (model, tea.Cmd) {
	m.list.Title = "Songs"
	_ = msg.err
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
	return tea.Tick(COVER_DELAY, func(time.Time) tea.Msg {
		return coverDueMsg{song.path}
	})
}

func (m model) fetchCover(path string) tea.Cmd {
	if path != m.coverPath {
		return nil
	}
	return func() tea.Msg {
		return coverMsg{
			path:  path,
			cover: ReadCover(path),
		}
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
	_ = m.player.Play(song.path)
	m.list.SetDelegate(delegate{newDelegate(), song.path})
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

func newDelegate() list.DefaultDelegate {
	d := list.NewDefaultDelegate()
	d.ShowDescription = false
	d.SetSpacing(1)
	return d
}

func (d delegate) Render(w io.Writer, m list.Model, idx int, item list.Item) {
	if s, ok := item.(Song); ok && s.path == d.playing {
		s.title = "> " + s.title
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
