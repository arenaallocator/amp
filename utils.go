package main

import (
	"bytes"
	"errors"
	"image"
	"image/draw"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/dhowden/tag"
)

func LoadSongs(dir string) ([]Song, error) {
	var songs []Song
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		// want to check if the read file is a audio file or not.
		// two choices: filetype package or ext array and compare the ext.
		// filetype reads each file so would just slow the application. ext array is just accurate till the file names are accurate (unreliable)
		// going with ext array
		// TODO: FIND A BETTER AND FASTER WAY TO DO IT
		if !d.IsDir() && slices.Contains(audioExts, strings.ToLower(filepath.Ext(path))) {
			song, err := ReadSong(path)
			if err != nil {
				return err
			}
			songs = append(songs, song)
		}
		return nil
	})
	return songs, err
}

// `ReadSong` returns the song metadata and error if it fails to return metadata. Doesnt fail as if metadata read fails. it return the pre created song object.
func ReadSong(path string) (Song, error) {
	song := Song{path: path, title: filepath.Base(path), artist: "Unknown"}
	metadata, err := readMetadata(path)
	if err != nil {
		return song, err
	}
	if metadata == nil {
		return song, nil
	}
	if t := metadata.Title(); t != "" {
		song.title = t
	}
	if t := metadata.Artist(); t != "" {
		song.artist = t
	}
	return song, nil
}

// readMetadata opens the file from `path` and returns the metadata of the song file
func readMetadata(path string) (tag.Metadata, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() {
		err = errors.Join(err, f.Close())
	}()
	return tag.ReadFrom(f)
}

var blankCover = func() image.Image {
	blank := image.NewRGBA(image.Rect(0, 0, 400, 400))
	draw.Draw(blank, blank.Rect, image.White, image.Point{}, draw.Src)
	return blank
}()

// `ReadCover` returns the cover image. on any error return a white image. pure flashbang
func ReadCover(path string) image.Image {
	metadata, _ := readMetadata(path)
	if metadata != nil && metadata.Picture() != nil {
		if img, _, err := image.Decode(bytes.NewReader(metadata.Picture().Data)); err == nil {
			return img
		}
	}
	return blankCover
}
