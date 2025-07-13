package main

import (
	"log"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

type shellConfig struct {
	path string
	args []string
}

func fileExists(path string) bool {
	// we are not using os.IsNotExist(err) to check for the error
	// because fileExists("$@#\n") would return true
	// since a new line would return a different error
	if _, err := os.Stat(path); err != nil {
		return false
	}
	return true
}

// toUnixPath converts Windows file paths to Unix-style paths for WSL.
// On non-Windows systems, it returns the path unchanged.
func toUnixPath(path string) string {
	if runtime.GOOS != "windows" {
		return path
	}

	cmds := []string{}
	for _, arg := range strings.Fields(path) {
		if fileExists(arg) {
			arg = strings.ReplaceAll(path, "\\", "/")
		}
		cmds = append(cmds, arg)
	}
	return strings.Join(cmds, " ")
}

// getShellConfig creates a shellConfig based on the command and interactivity.
// It uses "SHELL" or "GALIAS_SHELL" environment variables for the shell path.
// Supports only unix and powershell.
func getShellConfig(command string, isInteractive bool) shellConfig {
	var shellPath string
	var cmdArgs []string

	shellPath = loadEnvSetting("SHELL", "GALIAS_SHELL")

	switch {
	case slices.Contains([]string{"pwsh", "powershell"}, shellPath):
		if isInteractive {
			cmdArgs = []string{command}
		} else {
			cmdArgs = []string{"-NoProfile", command}
		}
	default:
		command = toUnixPath(command)

		if isInteractive {
			cmdArgs = []string{"-i", "-c", command}
		} else {
			cmdArgs = []string{"-c", command}
		}
	}

	return shellConfig{path: shellPath, args: cmdArgs}
}

// getConfigDir returns the app's config directory, creating it if needed.
// Logs and exits on error.
func getConfigDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		log.Fatal(err)
	}
	configDir := filepath.Join(home, ".config", APP_NAME)
	if err := os.MkdirAll(configDir, 0755); err != nil {
		log.Fatal(err)
	}

	return configDir
}
