package main

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
)

var playedStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("212"))

type playerBar struct {
	song     Song
	pos      float64
	duration float64
	paused   bool
}

func initialPlayerBar() playerBar {
	return playerBar{
		song:     Song{title: "Song", artist: "Artist"},
		pos:      0,
		duration: 100,
	}
}

func (p playerBar) title(width int) string {
	i := ">"
	clock := fmt.Sprintf("%d:%02d", int(p.pos)/60, int(p.pos)%60) + "/" + fmt.Sprintf("%d:02%d", int(p.pos)/60, int(p.pos)%60)
	name := lipgloss.NewStyle().MaxWidth(max(width-len(clock)-1, 0)).Render(i + " " + p.song.title + " | " + p.song.artist)
	gap := max(width-lipgloss.Width(name)-len(clock), 1)
	return name + strings.Repeat(" ", gap) + clock
}

func (p playerBar) progressLine(width int) string {
	played := 0
	if p.duration > 0 {
		played = max(0, min(int(p.pos/p.duration*float64(width)), width))
	}
	return playedStyle.Render(strings.Repeat("-", played)) + strings.Repeat("-", width-played)
}

func (p playerBar) View(width int) string {
	i := width - listStyle.GetHorizontalFrameSize()
	if i <= 0 {
		return strings.Repeat("\n", 3)
	}
	title := lipgloss.NewStyle().MaxWidth(i).Render(p.title(i))
	return listStyle.Width(width).Render(title + "\n" + p.progressLine(i))
}
