package terminal

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// CommandInterceptor handles special commands and provides enhanced terminal experience
type CommandInterceptor struct {
	reader     *bufio.Reader
	currentDir string
}

// NewCommandInterceptor creates a new command interceptor
func NewCommandInterceptor() *CommandInterceptor {
	wd, _ := os.Getwd()
	return &CommandInterceptor{
		reader:     bufio.NewReader(os.Stdin),
		currentDir: wd,
	}
}

// StartEnhancedTerminal starts the enhanced terminal with command interception
func (ci *CommandInterceptor) StartEnhancedTerminal() error {
	// Clear screen and show banner
	ClearScreen()
	PrintBanner()
	fmt.Println()

	PrintInfo("Enhanced terminal started! Type 'kazumi' to see the creator's name.")
	fmt.Println()

	for {
		PrintPrompt(ci.currentDir)

		// Read user input
		input, err := ci.reader.ReadString('\n')
		if err != nil {
			return fmt.Errorf("read input: %w", err)
		}

		// Trim whitespace and newlines
		input = strings.TrimSpace(input)

		// Handle special commands
		if ci.handleSpecialCommand(input) {
			continue
		}

		if input == "" {
			continue
		}

		if err := ci.executeInput(input); err != nil {
			PrintError(err.Error())
		}
	}
}

// handleSpecialCommand handles special commands and returns true if handled
func (ci *CommandInterceptor) handleSpecialCommand(input string) bool {
	switch strings.ToLower(input) {
	case "kazumi":
		ClearScreen()
		PrintKazumi()
		fmt.Println()
		PrintSuccess("Creator revealed! Type any command to continue...")
		fmt.Println()
		return true

	case "clear", "cls":
		ClearScreen()
		PrintBanner()
		fmt.Println()
		return true

	case "help":
		ci.printHelp()
		return true

	case "exit", "quit":
		PrintInfo("Goodbye! Thanks for using Terminaz!")
		os.Exit(0)
		return true

	case "":
		return true
	}

	return false
}

// printHelp displays available commands
func (ci *CommandInterceptor) printHelp() {
	help := fmt.Sprintf(`
%s╔══════════════════════════════════════════════════════════════╗
║  %sAvailable Commands:%s                                        ║
║                                                              ║
║  %skazumi%s  - Display the creator's name in ASCII art          ║
║  %sclear%s   - Clear the terminal screen                        ║
║  %shelp%s    - Show this help message                          ║
║  %sexit%s    - Exit the terminal                               ║
║                                                              ║
║  %sAny other command will be executed normally.%s               ║
╚══════════════════════════════════════════════════════════════╝%s
`,
		BrightCyan,
		BrightYellow+Bold, Reset,
		BrightGreen, Reset,
		BrightGreen, Reset,
		BrightGreen, Reset,
		BrightGreen, Reset,
		BrightBlue, Reset,
		BrightCyan, Reset)

	fmt.Fprint(os.Stdout, help)
}

// executeInput runs user input, handling cd/npm/git with transitions and spinners
func (ci *CommandInterceptor) executeInput(input string) error {
	lower := strings.ToLower(strings.TrimSpace(input))

	// Handle cd specially to change our state
	if lower == "cd" || strings.HasPrefix(lower, "cd ") {
		target := strings.TrimSpace(input[2:])
		if target == "" { // go to home
			target = homeDir()
		}

		// Resolve path relative to currentDir
		var newPath string
		if filepath.IsAbs(target) {
			newPath = target
		} else {
			newPath = filepath.Join(ci.currentDir, target)
		}

		ShowTransition(fmt.Sprintf("Switching directory → %s", newPath))
		stop := StartSpinner("Opening path...")
		// Simulate a tiny transition feel
		time.Sleep(250 * time.Millisecond)
		// Check existence
		info, err := os.Stat(newPath)
		stop()
		if err != nil || !info.IsDir() {
			return fmt.Errorf("directory not found: %s", newPath)
		}
		ci.currentDir = filepath.Clean(newPath)
		PrintSuccess(ci.currentDir)
		return nil
	}

	// Long running pretty transitions
	var prettyLabel string
	if strings.HasPrefix(lower, "npm i") || strings.HasPrefix(lower, "npm install") {
		ShowTransition("Installing Node packages (npm)")
		prettyLabel = "npm install in progress..."
	} else if strings.HasPrefix(lower, "git ") {
		ShowTransition("Running Git operation")
		prettyLabel = "git in progress..."
	}

	// Execute through the platform shell to support pipes, &&, etc.
	shell, flag := platformShell()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cmd := exec.CommandContext(ctx, shell, flag, input)
	cmd.Dir = ci.currentDir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin

	var stop func()
	if prettyLabel != "" {
		stop = StartSpinner(prettyLabel)
	}

	startTime := time.Now()
	err := cmd.Run()
	if stop != nil {
		stop()
	}
	duration := time.Since(startTime)

	if err != nil {
		// Improve message when command not found
		if isNotFound(err) {
			return fmt.Errorf("command not found: %s", input)
		}
		return fmt.Errorf("command failed (%s): %w", duration.Truncate(time.Millisecond), err)
	}
	PrintSuccess(fmt.Sprintf("done in %s", duration.Truncate(10*time.Millisecond)))
	return nil
}

func isNotFound(err error) bool {
	var ee *exec.Error
	if errors.As(err, &ee) {
		return ee.Err == exec.ErrNotFound
	}
	return false
}

func platformShell() (shell, flag string) {
	if runtime.GOOS == "windows" {
		return "cmd.exe", "/C"
	}
	return "/bin/sh", "-lc"
}

func homeDir() string {
	if runtime.GOOS == "windows" {
		if v := os.Getenv("USERPROFILE"); v != "" {
			return v
		}
		return filepath.Join(os.Getenv("HOMEDRIVE"), os.Getenv("HOMEPATH"))
	}
	if v := os.Getenv("HOME"); v != "" {
		return v
	}
	return "/"
}
