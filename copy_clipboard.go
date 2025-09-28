package main

import (
	"os/exec"
	"runtime"
	"strings"
)

func getClipboardCommand() string {
	switch runtime.GOOS {
	case "darwin":
		return "pbcopy"
	case "windows":
		return "clip"
	default:
		// Try xclip first, fall back to xsel
		if _, err := exec.LookPath("xclip"); err == nil {
			return "xclip -selection clipboard"
		}
		return "xsel --clipboard --input"
	}
}

func copyToClipboard(text string) error {
	clipCmd := getClipboardCommand()
	parts := strings.Fields(clipCmd)

	cmd := exec.Command(parts[0], parts[1:]...)
	cmd.Stdin = strings.NewReader(text)
	return cmd.Run()
}
