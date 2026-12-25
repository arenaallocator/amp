package main

import (
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"os"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

const (
	imgX, imgY = 0, 0
	imgW, imgH = 12, 12
)

type model struct {
	picture                   image.Image
	windowWidth, windowHeight int
	protocol                  string
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.ImageSupportMsg:
		m.protocol = msg.Protocol.String()
	case tea.WindowSizeMsg:
		m.windowWidth, m.windowHeight = msg.Width, msg.Height

	case tea.KeyPressMsg:
		switch msg.String() {
		case "q", "esc", "ctrl+c":
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m model) View() tea.View {
	screen := lipgloss.NewStyle().Width(m.windowWidth).Height(m.windowHeight).Render()
	v := tea.NewView(screen)

	v.AltScreen = true
	v.Images = []tea.Image{{
		Image:  m.picture,
		X:      imgX,
		Y:      imgY,
		Width:  imgW,
		Height: imgH,
	}}
	return v
}

func main() {
	var picture image.Image
	if len(os.Args) > 1 {
		f, err := os.Open(os.Args[1])
		if err != nil {
			fmt.Println("Error opening image", err)
			os.Exit(1)
		}
		picture, _, err = image.Decode(f)
		_ = f.Close()
		if err != nil {
			fmt.Println("Error decoding image", err)
			os.Exit(1)
		}
	}

	if _, err := tea.NewProgram(model{picture: picture}).Run(); err != nil {
		fmt.Println("Error running program", err)
		os.Exit(1)
	}
}
