package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

var version = "v0.1.8"

func main() {
	if len(os.Args) > 1 && (os.Args[1] == "--version" || os.Args[1] == "-v") {
		fmt.Printf("dumb version %s\n", version)
		os.Exit(0)
	}

	if os.Getenv("TMUX") == "" {
		fmt.Fprintln(os.Stderr, "You must be inside tmux to run this.")
		os.Exit(1)
	}

	aiTool := "opencode"
	diffTool := "differ"

	if len(os.Args) > 1 {
		aiTool = os.Args[1]
	}
	if len(os.Args) > 2 {
		diffTool = os.Args[2]
	}

	currentDir, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error getting current working directory:", err)
		os.Exit(1)
	}

	aiPane := os.Getenv("TMUX_PANE")
	if aiPane == "" {
		fmt.Fprintln(os.Stderr, "Error: TMUX_PANE environment variable not set.")
		os.Exit(1)
	}

	dirName := filepath.Base(currentDir)

	// Name the current window after the base directory name
	cmd := exec.Command("tmux", "rename-window", "-t", aiPane, dirName)
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error renaming tmux window: %v\n", err)
		os.Exit(1)
	}

	// Split horizontally (top/bottom) - bottom gets 20% of the screen.
	cmd = exec.Command("tmux", "split-window", "-v", "-p", "20", "-t", aiPane, "-c", currentDir, "-P", "-F", "#{pane_id}")
	var outBottom bytes.Buffer
	cmd.Stdout = &outBottom
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error splitting bottom pane: %v\n", err)
		os.Exit(1)
	}

	bottomPane := strings.TrimSpace(outBottom.String())
	if bottomPane == "" {
		fmt.Fprintln(os.Stderr, "Error: Failed to obtain bottom pane ID from tmux.")
		os.Exit(1)
	}

	// Split the bottom pane vertically (left/right) - right gets 50% of the screen.
	cmd = exec.Command("tmux", "split-window", "-h", "-p", "50", "-t", bottomPane, "-c", currentDir)
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error splitting bottom pane vertically: %v\n", err)
		os.Exit(1)
	}

	// Split the top pane vertically (left/right) - right gets 50% of the screen.
	cmd = exec.Command("tmux", "split-window", "-h", "-p", "50", "-t", aiPane, "-c", currentDir, "-P", "-F", "#{pane_id}")
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error splitting top right pane: %v\n", err)
		os.Exit(1)
	}

	diffPane := strings.TrimSpace(out.String())
	if diffPane == "" {
		fmt.Fprintln(os.Stderr, "Error: Failed to obtain diff pane ID from tmux.")
		os.Exit(1)
	}

	// Fire the commands using your tools
	cmd = exec.Command("tmux", "send-keys", "-t", aiPane, aiTool, "C-m")
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error sending keys to AI pane: %v\n", err)
		os.Exit(1)
	}

	cmd = exec.Command("tmux", "send-keys", "-t", diffPane, diffTool, "C-m")
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error sending keys to diff pane: %v\n", err)
		os.Exit(1)
	}

	// Select the ai pane for focus
	cmd = exec.Command("tmux", "select-pane", "-t", aiPane)
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error selecting AI pane: %v\n", err)
		os.Exit(1)
	}
}
