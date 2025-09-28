package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

func batExists() bool {
	if _, err := exec.LookPath("bat"); err == nil {
		return true
	}
	return false
}

func getFzfPreviewCommand(index int) string {
	if envCmd := os.Getenv("GAS_FZF_PREVIEW_CMD"); envCmd != "" {
		return envCmd
	}

	cmd := fmt.Sprintf("echo {%d} | base64 -d", index)

	if batExists() {
		cmd = cmd + " | bat --language=yaml --color=always"
	}

	return cmd
}

// Smart truncation that preserves important parts
func truncateCommand(cmd string, maxLen int) string {
	if len(cmd) <= maxLen {
		return cmd
	}

	// Try to break at logical points
	breakPoints := []string{" && ", " || ", " | ", "; "}
	for _, bp := range breakPoints {
		if idx := strings.Index(cmd, bp); idx != -1 && idx < maxLen-5 {
			return cmd[:idx] + "..."
		}
	}

	// Fall back to simple truncation
	return cmd[:maxLen-3] + "..."
}

// Show just the relevant part of the path
func truncatePath(path string, maxLen int) string {
	homeDir, _ := os.UserHomeDir()
	if homeDir != "" && strings.HasPrefix(path, homeDir) {
		path = "~" + path[len(homeDir):]
	}
	if len(path) <= maxLen {
		return path
	}

	// Show just the last directory or two
	base := filepath.Base(path)
	if len(base) <= maxLen {
		parent := filepath.Base(filepath.Dir(path))
		combined := parent + "/" + base
		if len(combined) <= maxLen {
			return "..." + combined
		}
	}

	// Just show the basename with ...
	if len(base) <= maxLen-3 {
		return "..." + base
	}

	return "..." + base[len(base)-(maxLen-3):]
}

func browseCommands(commands []TaskCommand, prompt string) (TaskCommand, string, error) {
	var sb strings.Builder
	sb.WriteString("Index Label Command Directory\n")

	for i, cmd := range commands {
		label := cmd.Label
		if label == "" {
			label = "-"
		}

		sb.WriteString(
			fmt.Sprintf("%d %s '%s' %s\x00%s\n",
				i,
				label,
				truncateCommand(cmd.Cmd, 50),
				truncatePath(cmd.Directory, 70),
				cmd.ToBase64(),
			))
	}

	s, err := buildFormattedString(sb.String())
	if err != nil {
		return TaskCommand{}, "", err
	}

	// Clean, simple header without extra formatting
	header := "ENTER=run • CTRL+D=delete • CTRL+E=edit • CTRL+Y=copy • F1=help"

	cmd := exec.Command(
		"fzf",
		"--ansi",
		"--border=rounded",
		"--header-lines=2",
		"--height=100%",
		"--header="+header,
		"--header-first", // Put header at the top
		"--delimiter=\\x00",
		"--with-nth=1", // Only show the formatted part
		"--preview="+getFzfPreviewCommand(2),
		"--preview-window=up:40%:wrap",
		"--prompt="+fmt.Sprintf("🔍 %s: ", prompt),
		"--expect=ctrl-d,ctrl-e,ctrl-y",
		"--bind=f1:preview(echo 'Gas Command Browser Help\n\nKEYBOARD SHORTCUTS:\n• ENTER     - Run the selected command\n• CTRL+D    - Delete the selected command\n• CTRL+E    - Edit the selected command\n• CTRL+Y    - Copy command to clipboard\n• F1        - Show this help\n• ESC       - Cancel and exit\n\nTIPS:\n• Use the preview window to see full command details\n• Type to search through commands, labels, and paths\n• Arrow keys or j/k to navigate')",
		"--wrap", // Enable text wrapping
	)

	cmd.Stdin = strings.NewReader(s)
	cmd.Stderr = os.Stderr

	output, err := cmd.Output()
	if err != nil {
		return TaskCommand{}, "", err
	}

	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	if len(lines) == 0 {
		return TaskCommand{}, "", fmt.Errorf("no selection made")
	}

	var action string
	var selection string

	if len(lines) == 1 {
		// No special key pressed, just Enter
		action = "run"
		selection = lines[0]
	} else {
		// Special key pressed
		action = strings.TrimSpace(lines[0])
		selection = strings.TrimSpace(lines[1])
	}

	if selection == "" {
		return TaskCommand{}, "", fmt.Errorf("no selection made")
	}

	strIndex := strings.Split(selection, " ")[0]
	intIndex, err := strconv.Atoi(strIndex)
	if err != nil || intIndex < 0 || intIndex >= len(commands) {
		return TaskCommand{}, "", fmt.Errorf("invalid selection index: %q", strIndex)
	}

	return commands[intIndex], action, nil
}

// Update main.go to use the new unified browser
func handleBrowseAction(
	db *DatabaseHistory,
	command TaskCommand,
	action string,
	verbose bool,
) {
	switch action {
	case "run":
		processCommand(*db, command, verbose) // You might want to make verbose configurable

	case "ctrl-d":
		if err := db.DeleteCommand(command); err != nil {
			log.Fatalf("error deleting command: %v\n", err)
		}
		fmt.Printf("Command deleted: %v\n", command.Cmd)

	case "ctrl-e":
		db.EditCommand(command)

	case "ctrl-y":
		if err := copyToClipboard(command.Cmd); err != nil {
			fmt.Printf("Failed to copy to clipboard: %v\n", err)
		}
		fmt.Printf("Command copied to clipboard: %v\n", command.Cmd)
		return
	}
}
func Browse(db *DatabaseHistory, cwd string) (TaskCommand, string, error) {
	commands, err := db.GetCommands(`
		SELECT * FROM history WHERE directory = ? ORDER BY timestamp DESC
	`, cwd)
	if err != nil {
		return TaskCommand{}, "", err
	}
	return browseCommands(commands, "Current Directory")
}

func BrowseAll(db *DatabaseHistory) (TaskCommand, string, error) {
	commands, err := db.GetCommands("SELECT * FROM history ORDER BY timestamp DESC")
	if err != nil {
		return TaskCommand{}, "", err
	}
	return browseCommands(commands, "All History")
}
