package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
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

func browseCommands(commands []TaskCommand, prompt string) (TaskCommand, string, error) {
	var sb strings.Builder
	sb.WriteString("Index Label Command Directory\n")

	for i, cmd := range commands {
		label := cmd.Label
		if label == "" {
			label = "-"
		}
		formattedCmd := cmd.Cmd
		if len(formattedCmd) > 50 {
			formattedCmd = formattedCmd[:47] + "..."
		}

		formattedDir := cmd.Directory
		if len(formattedDir) > 30 {
			formattedDir = formattedDir[:27] + "..."
		}
		sb.WriteString(
			fmt.Sprintf("%d %s '%s' %s\x00%s\n",
				i,
				label,
				formattedCmd,
				formattedDir,
				cmd.ToBase64(),
			))
	}

	s, err := buildFormattedString(sb.String())
	if err != nil {
		return TaskCommand{}, "", err
	}

	header := "\nEnter=run │ Ctrl+D=delete │ Ctrl+E=edit │ Ctrl+Y=copy │ F1=help"

	cmd := exec.Command(
		"fzf", "--wrap", "--header-lines=2",
		"--header", header,
		"--delimiter", "\\x00", "--with-nth", "1",
		"--preview", getFzfPreviewCommand(2),
		"--preview-window", "up",
		"--height=100%", "--border", "--ansi",
		"--prompt", fmt.Sprintf("🔍 %s: ", prompt),
		"--expect", "ctrl-d,ctrl-e,ctrl-y",
		"--bind", "f1:preview(echo 'Keyboard Shortcuts:\n\nEnter     - Run selected command\nCtrl+D    - Delete selected command\nCtrl+E    - Edit selected command\nCtrl+Y    - Copy command to clipboard\nF1        - Show this help\nEsc       - Cancel')",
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
