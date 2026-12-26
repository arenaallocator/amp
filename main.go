package main

import (
	"bytes"
	"fmt"
	"image"
	"image/draw"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"os"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/dhowden/tag"
)

const (
	imgX, imgY = 0, 0
	imgW       = 32
)

type model struct {
	picture                   image.Image
	windowWidth, windowHeight int
	protocol                  string
	metadata                  tag.Metadata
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
		Image: m.picture,
		X:     imgX,
		Y:     imgY,
		Width: imgW,
	}}
	return v
}

func main() {
	picture := createImage(400, 400)
	if len(os.Args) > 1 {
		f, err := os.Open(os.Args[1])
		if err != nil {
			fmt.Println("Error opening image", err)
			os.Exit(1)
		}
		metadata, err := GetSongMetadata(f)
		if err != nil {
			fmt.Println("failed to get song metadata", err)
		}
		pic := metadata.Picture()
		if pic != nil {
			fmt.Println("no cover art found")
		}
		picture, _, err = image.Decode(bytes.NewReader(pic.Data))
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

func createImage(w, h int) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(img, img.Bounds(), image.White, image.Point{}, draw.Src)
	return img
}
