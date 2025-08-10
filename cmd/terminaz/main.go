package main

import (
	"fmt"
	"os"

	"terminaz/internal/terminal"
)

func main() {
	// Create and start the enhanced terminal
	interceptor := terminal.NewCommandInterceptor()
	if err := interceptor.StartEnhancedTerminal(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
