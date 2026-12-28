package main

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
