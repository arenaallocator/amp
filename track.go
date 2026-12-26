package main

import (
	"bytes"
	"image"
	"os"

	"github.com/dhowden/tag"
)

type Track struct {
	Title, Album, Artist string
	Cover                image.Image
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
	if pic := meta.Picture(); pic != nil {
		img, _, err := image.Decode(bytes.NewReader(pic.Data))
		if err == nil {
			t.Cover = img
		}
		if err != nil || img == nil {
			// have to add a default png or white image as placeholder if there is no image
		}
	}

	err = f.Close()
	if err != nil {
		return t, err
	}
	return t, nil
}
