package main

import (
	"io"
	"os"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/pkg/stdcopy"
	"golang.org/x/term"
)

func streamHijackedResponse(resp types.HijackedResponse, tty bool) error {
	defer resp.Close()

	copyInput := func() {
		_, _ = io.Copy(resp.Conn, os.Stdin)
	}

	runOutput := func() error {
		go copyInput()
		if tty {
			_, err := io.Copy(os.Stdout, resp.Reader)
			return err
		}
		_, err := stdcopy.StdCopy(os.Stdout, os.Stderr, resp.Reader)
		return err
	}

	if tty && term.IsTerminal(int(os.Stdin.Fd())) {
		state, err := term.MakeRaw(int(os.Stdin.Fd()))
		if err != nil {
			return err
		}
		defer func() {
			_ = term.Restore(int(os.Stdin.Fd()), state)
		}()
		return runOutput()
	}

	return runOutput()
}
