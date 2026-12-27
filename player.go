package main

import (
	"bufio"
	"encoding/json"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

type Player struct {
	cmd  *exec.Cmd
	conn net.Conn
	dir  string
}

func NewPlayer() (*Player, error) {
	// create temp dir
	dir, err := os.MkdirTemp("", "player-")
	if err != nil {
		return nil, err
	}
	sock := filepath.Join(dir, "mpv.sock")
	cmd := exec.Command("mpv", "--idle", "--no-video", "--no-terminal", "--gapless-audio=yes", "--prefetch-playlist=yes", "--input-ipc-server="+sock)
	if err := cmd.Start(); err != nil {
		err := os.RemoveAll(dir)
		if err != nil {
			return nil, err
		}
		return nil, err
	}
	p := &Player{cmd: cmd, dir: dir}
	for range 100 {
		if p.conn, err = net.Dial("unix", sock); err == nil {
			return p, nil
		}
		time.Sleep(20 * time.Millisecond)
	}
	return nil, err
}

func (p *Player) send(args ...any) error {
	return json.NewEncoder(p.conn).Encode(map[string]any{"command": args})
}

func (p *Player) Play(path string) error {
	if err := p.send("loadfile", path); err != nil {
		return err
	}
	return p.send("set_property", "pause", false)
}

func (p *Player) TogglePause() error {
	return p.send("cycle", "pause")
}

func (p *Player) Close() error {
	if p.conn != nil {
		err := p.conn.Close()
		if err != nil {
			return err
		}
	}
	err := p.cmd.Process.Kill()
	if err != nil {
		return err
	}
	err = p.cmd.Wait()
	if err != nil {
		return err
	}
	err = os.RemoveAll(p.dir)
	if err != nil {
		return err
	}
	return nil
}

func (p *Player) Listen(ended func()) {
	lines := bufio.NewScanner(p.conn)
	for lines.Scan() {
		var e struct{ Event, Reason string }
		if json.Unmarshal(lines.Bytes(), &e) == nil && e.Event == "end-file" && e.Reason == "eof" {
			ended()
		}
	}
}
