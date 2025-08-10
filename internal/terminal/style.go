package terminal

import (
	"fmt"
	"os"
	"strings"
	"time"
)

// ANSI color codes
const (
	Reset     = "\033[0m"
	Bold      = "\033[1m"
	Dim       = "\033[2m"
	Italic    = "\033[3m"
	Underline = "\033[4m"
	Blink     = "\033[5m"
	Reverse   = "\033[7m"
	Hidden    = "\033[8m"
	Strike    = "\033[9m"

	// Colors
	Black   = "\033[30m"
	Red     = "\033[31m"
	Green   = "\033[32m"
	Yellow  = "\033[33m"
	Blue    = "\033[34m"
	Magenta = "\033[35m"
	Cyan    = "\033[36m"
	White   = "\033[37m"

	// Bright colors
	BrightBlack   = "\033[90m"
	BrightRed     = "\033[91m"
	BrightGreen   = "\033[92m"
	BrightYellow  = "\033[93m"
	BrightBlue    = "\033[94m"
	BrightMagenta = "\033[95m"
	BrightCyan    = "\033[96m"
	BrightWhite   = "\033[97m"

	// Background colors
	BgBlack   = "\033[40m"
	BgRed     = "\033[41m"
	BgGreen   = "\033[42m"
	BgYellow  = "\033[43m"
	BgBlue    = "\033[44m"
	BgMagenta = "\033[45m"
	BgCyan    = "\033[46m"
	BgWhite   = "\033[47m"
)

// PrintBanner displays the beautiful terminal banner
func PrintBanner() {
	banner := fmt.Sprintf(`
%s╔══════════════════════════════════════════════════════════════╗
║  %s██╗  ██╗ █████╗ ███████╗██╗   ██╗███╗   ███╗██╗%s  %sTerminal Enhanced%s  ║
║  %s██║ ██╔╝██╔══██╗╚══███╔╝██║   ██║████╗ ████║██║%s  %sVersion 1.0%s      ║
║  %s█████╔╝ ███████║  ███╔╝ ██║   ██║██╔████╔██║██║%s  %sBy Kazumi%s        ║
║  %s██╔═██╗ ██╔══██║ ███╔╝  ██║   ██║██║╚██╔╝██║██║%s  %sType 'kazumi'%s     ║
║  %s██║  ██╗██║  ██║███████╗╚██████╔╝██║ ╚═╝ ██║██║%s  %sfor magic!%s       ║
║  %s╚═╝  ╚═╝╚═╝  ╚═╝╚══════╝ ╚═════╝ ╚═╝     ╚═╝╚═╝%s                    ║
╚══════════════════════════════════════════════════════════════╝%s
`,
		BrightCyan, BrightMagenta, Reset, BrightYellow, Bold, Reset,
		BrightMagenta, Reset, BrightYellow, Bold, Reset,
		BrightMagenta, Reset, BrightYellow, Bold, Reset,
		BrightMagenta, Reset, BrightYellow, Bold, Reset,
		BrightMagenta, Reset, BrightYellow, Bold, Reset,
		BrightMagenta, Reset, BrightCyan, Reset)

	fmt.Fprint(os.Stdout, banner)
}

// PrintKazumi displays the creator's name in beautiful ASCII art
func PrintKazumi() {
	kazumi := fmt.Sprintf(`
%s
%s╔══════════════════════════════════════════════════════════════╗
║%s
║  %s██╗  ██╗ █████╗ ███████╗██╗   ██╗███╗   ███╗██╗%s
║  %s██║ ██╔╝██╔══██╗╚══███╔╝██║   ██║████╗ ████║██║%s
║  %s█████╔╝ ███████║  ███╔╝ ██║   ██║██╔████╔██║██║%s
║  %s██╔═██╗ ██╔══██║ ███╔╝  ██║   ██║██║╚██╔╝██║██║%s
║  %s██║  ██╗██║  ██║███████╗╚██████╔╝██║ ╚═╝ ██║██║%s
║  %s╚═╝  ╚═╝╚═╝  ╚═╝╚══════╝ ╚═════╝ ╚═╝     ╚═╝╚═╝%s
║%s
║  %sCreator & Developer%s
║  %sMade with ❤️  and ☕%s
║%s
╚══════════════════════════════════════════════════════════════╝%s
`,
		Reset,
		BrightCyan,
		Reset,
		BrightMagenta, Reset,
		BrightMagenta, Reset,
		BrightMagenta, Reset,
		BrightMagenta, Reset,
		BrightMagenta, Reset,
		BrightMagenta, Reset,
		Reset,
		BrightYellow+Bold, Reset,
		BrightGreen, Reset,
		Reset,
		BrightCyan, Reset)

	fmt.Fprint(os.Stdout, kazumi)
}

// PrintPrompt displays a beautiful custom prompt with the current directory
func PrintPrompt(currentDir string) {
	prompt := fmt.Sprintf("%s%sterminaz%s %s→%s %s%s%s ",
		BrightCyan, Bold, Reset,
		BrightMagenta, Reset,
		BrightGreen, currentDir, Reset,
	)
	fmt.Fprint(os.Stdout, prompt)
}

// PrintError displays error messages in red
func PrintError(msg string) {
	fmt.Fprintf(os.Stderr, "%s%sERROR:%s %s\n", BrightRed, Bold, Reset, msg)
}

// PrintSuccess displays success messages in green
func PrintSuccess(msg string) {
	fmt.Fprintf(os.Stdout, "%s%sSUCCESS:%s %s\n", BrightGreen, Bold, Reset, msg)
}

// PrintInfo displays info messages in blue
func PrintInfo(msg string) {
	fmt.Fprintf(os.Stdout, "%s%sINFO:%s %s\n", BrightBlue, Bold, Reset, msg)
}

// PrintWarning displays warning messages in yellow
func PrintWarning(msg string) {
	fmt.Fprintf(os.Stdout, "%s%sWARNING:%s %s\n", BrightYellow, Bold, Reset, msg)
}

// ClearScreen clears the terminal screen
func ClearScreen() {
	fmt.Fprint(os.Stdout, "\033[2J\033[H")
}

// IsKazumiCommand checks if the input is the special kazumi command
func IsKazumiCommand(input string) bool {
	return strings.TrimSpace(strings.ToLower(input)) == "kazumi"
}

// ShowTransition prints a simple transition banner
func ShowTransition(title string) {
	fmt.Fprintf(os.Stdout, "%s%s\n╔══════════════════════════════════════════════════════╗\n║ %s%-50s%s ║\n╚══════════════════════════════════════════════════════╝\n%s",
		BrightCyan, Bold, BrightMagenta, title, BrightCyan, Reset,
	)
}

// Spinner is a simple animated spinner for long-running commands
type Spinner struct {
	stopCh chan struct{}
}

// StartSpinner starts the spinner with a label; call returned stop() to end it
func StartSpinner(label string) (stop func()) {
	frames := []rune{'⠋', '⠙', '⠹', '⠸', '⠼', '⠴', '⠦', '⠧', '⠇', '⠏'}
	s := &Spinner{stopCh: make(chan struct{})}
	go func() {
		i := 0
		for {
			select {
			case <-s.stopCh:
				// Clear spinner line
				fmt.Fprint(os.Stdout, "\r                                        \r")
				return
			default:
				fmt.Fprintf(os.Stdout, "%s%s%c%s %s%s", BrightYellow, Bold, frames[i%len(frames)], Reset, label, "\r")
				time.Sleep(120 * time.Millisecond)
				i++
			}
		}
	}()
	return func() { close(s.stopCh) }
}
