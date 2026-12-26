package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
)

type Config struct {
	Dirs []string `toml:"dirs"`
}

func loadConfig() (Config, error) {
	var cfg Config
	base, err := os.UserConfigDir()
	if err != nil {
		return cfg, err
	}

	path := filepath.Join(base, "amp", "config.toml")
	_, err = toml.DecodeFile(path, &cfg)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			cfg.Dirs = []string{"~/Music"}
		} else {
			return cfg, fmt.Errorf("%s : %v", path, err)
		}
	}

	if len(cfg.Dirs) == 0 {
		return cfg, fmt.Errorf("%s: no dirs listed", path)
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return cfg, err
	}
	for i, dir := range cfg.Dirs {
		if dir == "~" || strings.HasPrefix(dir, "~/") {
			dir = home + dir[1:]
		}
		cfg.Dirs[i] = filepath.Clean(dir)

		x, err := os.Stat(dir)
		if err != nil {
			return cfg, fmt.Errorf("config dir: %v", err)
		}
		if !x.IsDir() {
			return cfg, fmt.Errorf("config dir: %s is not a directory", dir)

		}
		cfg.Dirs[i] = dir
	}
	return cfg, nil
}
