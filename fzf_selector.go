package main

import (
	"fmt"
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

func selectCommands(commands []TaskCommand, prompt string) ([]TaskCommand, error) {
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
				cmd.Cmd,
				cmd.Directory,
				cmd.ToBase64(),
			))
	}

	s, err := buildFormattedString(sb.String())
	if err != nil {
		return []TaskCommand{}, err
	}

	cmd := exec.Command(
		"fzf", "--wrap", "--header-lines=2",
		"-m", // multi select
		"--delimiter", "\\x00", "--with-nth", "1",
		"--preview", getFzfPreviewCommand(2),
		"--preview-window", "up",
		"--height=100%", "--border", "--ansi",
		"--prompt", fmt.Sprintf("🔍 %s: ", prompt),
	)

	cmd.Stdin = strings.NewReader(s)
	cmd.Stderr = os.Stderr

	output, err := cmd.Output()
	if err != nil {
		return []TaskCommand{}, err
	}

	result := strings.TrimSpace(string(output))

	selectedCommands := make([]TaskCommand, 0)

	for line := range strings.SplitSeq(result, "\n") {
		strIndex := strings.Split(line, " ")[0]
		intIndex, err := strconv.Atoi(strIndex)
		if err != nil || intIndex < 0 || intIndex >= len(commands) {
			return []TaskCommand{},
				fmt.Errorf("invalid selection index: %q (parsed as %d), error: %v", strIndex, intIndex, err)
		}
		selectedCommands = append(selectedCommands, commands[intIndex])
	}

	return selectedCommands, nil

}

func selectCommand(commands []TaskCommand, prompt string) (TaskCommand, error) {
	command, err := selectCommands(commands, prompt)
	if err != nil {
		return TaskCommand{}, err
	}
	return command[0], err
}
