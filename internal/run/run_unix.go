//go:build !windows

//nolint:darwin
package run

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"syscall"

	"github.com/creack/pty"
	"golang.org/x/term"
)

// Run starts the user's shell inside a PTY and proxies stdio.
func Run() error {
	shell := os.Getenv("SHELL")
	if shell == "" {
		shell = "/bin/sh"
	}

	cmd := exec.Command(shell)
	cmd.Env = os.Environ()

	// Create pty
	pts, tty, err := pty.Open()
	if err != nil {
		return fmt.Errorf("open pty: %w", err)
	}
	defer func() { _ = pts.Close() }()
	defer func() { _ = tty.Close() }()

	// Set raw mode on stdin
	oldState, err := term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		return fmt.Errorf("make raw: %w", err)
	}
	defer func() { _ = term.Restore(int(os.Stdin.Fd()), oldState) }()

	// Window size
	if size, err := pty.GetsizeFull(os.Stdin); err == nil {
		_ = pty.Setsize(pts, size)
	}

	// Resize on SIGWINCH
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGWINCH)
	go func() {
		for range ch {
			if size, err := pty.GetsizeFull(os.Stdin); err == nil {
				_ = pty.Setsize(pts, size)
			}
		}
	}()

	// Attach pty to command
	cmd.Stdout = tty
	cmd.Stdin = tty
	cmd.Stderr = tty
	cmd.SysProcAttr = &syscall.SysProcAttr{Setctty: true, Setsid: true}

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start shell: %w", err)
	}

	// Proxy data between user's stdio and the pty
	go func() { _, _ = io.Copy(pts, os.Stdin) }()
	_, _ = io.Copy(os.Stdout, pts)

	return cmd.Wait()
}
