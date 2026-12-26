package main

import (
	"os"

	"github.com/dhowden/tag"
)

func GetSongMetadata(song *os.File) (tag.Metadata, error) {
	m, err := tag.ReadFrom(song)
	if err != nil {
		return nil, err
	}
	return m, nil
}
