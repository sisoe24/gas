package main

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

type Config struct {
	TempDir             string           `json:"tempDir"`
	LanguageProfilesMap languageProfiles `json:"languages"`
	DatabaseFilePath    string
	db                  *HistoryManager
}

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
// It uses "SHELL" or "GRUN_SHELL" environment variables for the shell path.
// Supports only unix and powershell.
func getShellConfig(command string, isInteractive bool) shellConfig {
	var shellPath string
	var cmdArgs []string

	shellPath = getEnv("SHELL", "GRUN_SHELL")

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

// loadConfig initializes the configuration from defaults and overrides them with a custom file if present.
// It sets up paths for the temp directory and database, allowing overrides via GRUN_TEMP_DIR and GRUN_HISTORY_PATH.
//
// Parameters:
//   - configRoot: Directory for config and database files.
//   - defaultConfig: Default config as JSON bytes.
//
// Returns:
//
//	A Config struct with the loaded values or exits on error.
func loadConfig(configRoot string, defaultConfig []byte) Config {
	configPath := filepath.Join(configRoot, CONFIG_FILE_NAME)

	config := Config{
		DatabaseFilePath: filepath.Join(configRoot, DB_FILE_NAME),
	}

	if err := json.Unmarshal(defaultConfig, &config); err != nil {
		log.Fatalf("Error parsing embedded %s: %v", CONFIG_FILE_NAME, err)
	}

	// If user has a custom json, load that instead
	if fileExists(configPath) {
		data, err := os.ReadFile(configPath)
		if err != nil {
			log.Fatalf("Error reading %s: %v", CONFIG_FILE_NAME, err)
		}
		if err := json.Unmarshal(data, &config); err != nil {
			log.Fatalf("Error parsing %s: %v", CONFIG_FILE_NAME, err)
		}
	}

	if config.TempDir == "" {
		config.TempDir = filepath.Join(os.TempDir(), APP_NAME)
	}

	if envTemp := os.Getenv("GRUN_TEMP_DIR"); envTemp != "" {
		config.TempDir = envTemp
	}

	if err := os.MkdirAll(config.TempDir, 0755); err != nil {
		log.Fatalf("error creating temporary directory: %v", err)
	}

	if envHistory := os.Getenv("GRUN_HISTORY_PATH"); envHistory != "" {
		config.DatabaseFilePath = envHistory
	}

	return config
}
