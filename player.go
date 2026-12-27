package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"net"
	"os"
	"os/exec"
	"syscall"
)

type Player struct {
	cmd  *exec.Cmd
	conn net.Conn
}

func NewPlayer() (*Player, error) {
	// create a socket pair to connect with mpv
	fds, err := syscall.Socketpair(syscall.AF_UNIX, syscall.SOCK_STREAM|syscall.SOCK_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}
	// create two socket files
	amp := os.NewFile(uintptr(fds[0]), "amp")
	mpv := os.NewFile(uintptr(fds[1]), "mpv")

	// defer close them and join error if any of them fail
	defer func() {
		errors.Join(err, amp.Close(), mpv.Close())
	}()

	// get the conn
	conn, err := net.FileConn(amp)
	if err != nil {
		return nil, err
	}
	// run mpv
	cmd := exec.Command("mpv", "--idle", "--no-video", "--no-terminal", "--gapless-audio=yes", "--prefetch-playlist=yes", "--input-ipc-client=fd://3")
	cmd.ExtraFiles = []*os.File{mpv}
	if err := cmd.Start(); err != nil {
		conn.Close()
		return nil, err
	}
	return &Player{cmd: cmd, conn: conn}, nil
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
	// collecting errors like pokemons
	return errors.Join(p.conn.Close(), p.cmd.Wait())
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
