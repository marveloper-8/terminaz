//go:build windows

package run

import (
	"fmt"
	"os"
	"os/exec"
	"syscall"

	"golang.org/x/sys/windows"
)

// enableVT attempts to enable ANSI escape processing so colors work.
func enableVT() error {
	h := windows.Handle(os.Stdout.Fd())
	var mode uint32
	if err := windows.GetConsoleMode(h, &mode); err != nil {
		return err
	}
	mode |= windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING
	return windows.SetConsoleMode(h, mode)
}

// Run launches the default shell attached to the current console.
// On Windows we rely on the existing console instead of spawning a PTY window.
func Run() error {
	_ = enableVT()

	// Prefer PowerShell if available
	shell := os.Getenv("COMSPEC")
	if shell == "" {
		shell = "cmd.exe"
	}

	// If user prefers PowerShell, try that
	if ps := os.Getenv("TERMINAZ_SHELL"); ps != "" {
		shell = ps
	}

	cmd := exec.Command(shell)
	cmd.Env = os.Environ()
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: false}

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start shell: %w", err)
	}
	return cmd.Wait()
}
