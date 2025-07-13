package main

import (
	"fmt"
	"os"
	"os/exec"
)

func fzfExists() bool {
	if _, err := exec.LookPath("fzf"); err == nil {
		return true
	}
	fmt.Fprintf(os.Stderr, "fzf is not found in PATH\n")
	return false
}

func batExists() bool {
	if _, err := exec.LookPath("bat"); err == nil {
		return true
	}
	return false
}

func getScriptPreviewCommand(index int) string {
	if envCmd := os.Getenv("GALIAS_SCRIPT_PREVIEW_CMD"); envCmd != "" {
		return envCmd
	}

	cmd := fmt.Sprintf("cat {%d}", index)

	if batExists() {
		cmd = fmt.Sprintf("bat {%d} --color=always", index)
	}

	return cmd
}

func getFzfPreviewCommand(index int) string {
	if envCmd := os.Getenv("GALIAS_FZF_PREVIEW_CMD"); envCmd != "" {
		return envCmd
	}

	cmd := fmt.Sprintf("echo {%d} | base64 -d", index)

	if batExists() {
		cmd = cmd + " | bat --language=yaml --color=always"
	}

	return cmd
}
