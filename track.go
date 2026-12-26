package main

import (
	"os"

	"github.com/dhowden/tag"
)

type Track struct {
	Title, Album, Artist string
}

type Playlist struct {
	Directory string
	Tracks    []Track
	Err       error
}

func GetTrackInfo(path string) (Track, error) {
	t := Track{Title: "Unknown", Album: "Unknown", Artist: "Unknown"}
	f, err := os.Open(path)
	if err != nil {
		return t, err
	}
	meta, err := tag.ReadFrom(f)
	if err != nil {
		return t, err
	}
	if s := meta.Title(); s != "" {
		t.Title = s
	}
	if s := meta.Artist(); s != "" {
		t.Artist = s
	}
	err = f.Close()
	if err != nil {
		return t, err
	}
	return t, nil
}

type song struct {
	idx    int
	path   string
	title  string
	artist string
}

func (s song) Title() string {
	return s.title
}

func (s song) Description() string {
	return s.artist
}

func (s song) FilterValue() string {
	return s.title + " " + s.artist
}
