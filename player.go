package main

import (
	"net"
	"os"
	"os/exec"
	"path/filepath"
)

type Player struct {
	cmd  *exec.Cmd
	conn net.Conn
	dir  string
}

func NewPlayer() (*Player, error) {
	dir, err := os.MkdirTemp("", "player-")
	if err != nil {
		return nil, err
	}
	sock := filepath.Join("mpv.sock")
	cmd := exec.Command("mpv", "--idle", "--no-video", "--no-terminal", "--input-ipc-server="+sock)
	if err := cmd.Start(); err != nil {
		os.RemoveAll(dir)
		return nil, err
	}
	p := &Player{cmd: cmd, dir: dir}
	if p.conn, err = net.Dial("unix", sock); err == nil {
		return p, nil
	}
	return nil, err
}

func (p *Player) Close() {
	if p.conn != nil {
		p.conn.Close()
	}
	p.cmd.Process.Kill()
	p.cmd.Wait()
	os.RemoveAll(p.dir)
}
