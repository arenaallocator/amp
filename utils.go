package main

import (
	"io/fs"
	"os"
	"path/filepath"

	"github.com/dhowden/tag"
)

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
