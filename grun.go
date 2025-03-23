package main

import (
	"bufio"
	"embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

//go:embed grun.json
var embeddedConfig embed.FS

const (
	APP_NAME         = "grun"
	CONFIG_FILE_NAME = "grun.json"
	DB_FILE_NAME     = "grun.sqlite"
)

type languageProfile struct {
	Exec    []string `json:"exec"`
	Snippet []string `json:"snippet"`
}

type languageProfiles map[string]languageProfile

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

func requestConfirmation() bool {
	fmt.Printf("Are you sure? y/n\n")
	reader := bufio.NewReader(os.Stdin)
	text, _ := reader.ReadString('\n')
	return strings.TrimSpace(text) == "y"
}

func fzfExists() bool {
	if _, err := exec.LookPath("fzf"); err == nil {
		return true
	}
	fmt.Fprintf(os.Stderr, "fzf is not found in PATH\n")
	return false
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

// getEnv retrieves the value of `key` or falls back to `fallback`.
// Logs a fatal error if neither is set or empty.
func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		value = os.Getenv(fallback)
		if value == "" {
			log.Fatalf("error: %s or %s not set.", key, fallback)
		}
	}
	return value
}

// openEditor opens a file in the editor specified by "EDITOR" or "GRUN_EDITOR".
// It redirects the editor's output and logs any errors before exiting.
func openEditor(file string) {
	editor := getEnv("EDITOR", "GRUN_EDITOR")

	cmd := exec.Command(editor, file)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		log.Fatal(err)
	}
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

func listLanguages(config Config) {
	fmt.Printf("Ext.   | Command\n")
	fmt.Printf("──────────────────────────────\n")
	for k, v := range config.LanguageProfilesMap {
		padding := strings.Repeat(" ", 5-len(k))
		fmt.Printf("- %s%s: %s\n", k, padding, strings.Join(v.Exec, " "))
	}
	fmt.Printf("──────────────────────────────\n")
}

func handleError(err error, message string) bool {
	if err != nil {
		if errors.Is(err, ErrNoCommandFound) {
			fmt.Println(err)
			return false
		} else if strings.Contains(err.Error(), "exit status 130") {
			// does not feel right but it works for now (ctrl+c while inside fzf)
			return false
		}
		log.Fatalf("%s: %v\n", message, err)
	}
	return true
}

func main() {
	var (
		// UTILS
		actionConfig    = flag.Bool("sample-config", false, "Print a sample config.json")
		actionLanguages = flag.Bool("languages", false, "List all supported language commands")
		flagVerbose     = flag.Bool("v", false, "Show execution commands")
		flagLabel       = flag.String("label", "", "Optional label for commands or files")
		flagPathDB      = flag.Bool("db-path", false, "Database path")

		// RUN COMMANDS
		actionRun       = flag.String("run", "", "Execute a command")
		actionAdd       = flag.String("add", "", "Adds the command to the history without executing")
		actionSelect    = flag.Bool("select", false, "Select and execute a command from the directory list")
		actionHistory   = flag.Bool("history", false, "Select and execute a command from the full history")
		actionEdit      = flag.Bool("edit", false, "Edit a selected command. Use with caution.")
		actionLast      = flag.Bool("last", false, "Show the last command in the current directory")
		actionRemoveDir = flag.Bool("remove-directory", false, "Delete stored directory commands file")
		actionRemoveCmd = flag.Bool("remove-command", false, "Delete specific stored command")
		actionClearAll  = flag.Bool("clear-all", false, "Delete all stored commands")
		actionClearDir  = flag.Bool("clear-dir", false, "Delete current directory commands")
		flagInteractive = flag.Bool("int", false, "Use interactive shell ($SHELL -i)")
		flagEnv         = flag.String("env", "", "Save current environment for command")

		// TEMP FILES
		actionNewTemp    = flag.String("new", "", "Create a new temporary file for the specified language")
		flagTempName     = flag.String("name", "", "Defined custom name for temporary file")
		actionSelectTemp = flag.Bool("select-temp", false, "Select a recently created temporary file")
		actionClearTemp  = flag.Bool("clear-temp", false, "Delete all temporary files")
		flagOutputDir    = flag.String("out", "", "Specify an output directory for the temporary file")
		actionTempDir    = flag.Bool("tempdir", false, "Show the temporary file directory path")
	)

	flag.Usage = usage
	flag.Parse()

	// XXX: not sure if I want to keep this around and fallback on quoted arguments
	flagArgs := ""
	for _, arg := range flag.Args() {
		if flag.Lookup(arg[1:]) != nil {
			break
		}
		flagArgs += " " + arg
	}

	defaultConfig, err := embeddedConfig.ReadFile(CONFIG_FILE_NAME)
	if err != nil {
		log.Fatalf("error loading embedded %s: %v", CONFIG_FILE_NAME, err)
	}

	configRoot := getConfigDir()
	config := loadConfig(configRoot, defaultConfig)

	db, err := OpenGrunDatabase(config.DatabaseFilePath)
	if err != nil {
		log.Fatalf("error opening database: %v\n", err)
	}
	defer db.Close()

	config.db = db

	cwd, err := os.Getwd()
	if err != nil {
		log.Fatalf("error getting current working directory: %v\n", err)
	}

	var outputTempDir string

	if *flagOutputDir != "" {
		outputTempDir = *flagOutputDir
	} else {
		outputTempDir = config.TempDir
	}

	switch {
	// UTILS
	case *actionConfig:
		fmt.Println(getSampleConfig())
		os.Exit(0)

	case *flagPathDB:
		fmt.Println(config.DatabaseFilePath)
		os.Exit(0)

	case *actionLanguages:
		listLanguages(config)
		os.Exit(0)

	// TEMP FILES
	case *actionClearTemp:
		DeleteTempFiles(GetTempFiles(config.TempDir))
		os.Exit(0)

	case *actionTempDir:
		fmt.Println(outputTempDir)
		os.Exit(0)

	case *actionSelectTemp:
		if !fzfExists() {
			return
		}
		file, err := SelectTempFile(GetTempFiles(config.TempDir))
		if err != nil {
			log.Fatalf("error selecting temporary file: %v\n", err)
		}
		openEditor(file)
		os.Exit(0)

	case *actionNewTemp != "":
		ext := *actionNewTemp
		lang, ok := config.LanguageProfilesMap[ext]
		if !ok {
			listLanguages(config)
			log.Fatalf("Invalid extension: %s\n", ext)
		}
		filePath, err := CreateTempFile(lang, outputTempDir, ext, *flagTempName, *flagLabel)
		if err != nil {
			log.Fatalf("error creating temporary file: %v\n", err)
		}
		openEditor(filePath)
		os.Exit(0)

	// RUN COMMANDS
	case *actionLast:
		command, err := db.GetDirectoryCommand(cwd)
		handleError(err, "error getting directory command")
		fmt.Print(command)
		os.Exit(0)

	case *actionClearAll:
		if !requestConfirmation() {
			fmt.Println("Abort")
			os.Exit(0)
			return
		}
		err := db.DeleteAllHistory()
		if err != nil {
			log.Fatalf("error deleting history: %v\n", err)
		}
		fmt.Println("History cleared.")
		os.Exit(0)

	case *actionClearDir:
		if !requestConfirmation() {
			fmt.Println("Abort")
			os.Exit(0)
			return
		}
		err := db.DeleteDirectoryHistory(cwd)
		if err != nil {
			log.Fatalf("error deleting directory from history: %v\n", err)
		}
		fmt.Println("History cleared.")
		os.Exit(0)

	case *actionEdit:
		if !fzfExists() {
			return
		}
		_, err := db.EditCommand()
		if err != nil {
			log.Fatalf("error editing command: %v\n", err)
		}
		os.Exit(0)

	case *actionRemoveCmd:
		if !fzfExists() {
			return
		}
		err := db.RemoveCommand(cwd)
		if !handleError(err, "error removing command") {
			return
		}
		fmt.Println("Command removed.")
		os.Exit(0)

	case *actionRemoveDir:
		if !fzfExists() {
			return
		}
		err := db.RemoveDirectoryCommand()
		if !handleError(err, "error removing directory") {
			return
		}
		fmt.Println("Directory removed.")
		os.Exit(0)

	case *actionAdd != "":
		cmd := NewCommand(
			cwd,
			*actionAdd+flagArgs,
			*flagLabel,
			*flagEnv,
			*flagInteractive,
		)
		record, err := db.UpsertCommand(cmd)
		if err != nil {
			log.Fatalf("error inserting command: %v\n", err)
		}
		fmt.Printf("Command added successfully: %s\n", record.ID)
		os.Exit(0)

	case *actionRun != "":
		record, err := db.FindFromLabel(cwd, *actionRun)
		if err != nil {
			cmd := NewCommand(
				cwd,
				*actionRun+flagArgs,
				*flagLabel,
				*flagEnv,
				*flagInteractive,
			)
			record, err = db.UpsertCommand(cmd)
			if err != nil {
				log.Fatalf("error inserting command: %v\n", err)
			}
		}

		processCommand(config, record, *flagVerbose)
		os.Exit(0)

	case *actionSelect:
		if !fzfExists() {
			return
		}
		cmd, err := db.SelectFromDirectory(cwd)
		if !handleError(err, "error selecting from directory") {
			return
		}
		processCommand(config, cmd, *flagVerbose)
		os.Exit(0)

	case *actionHistory:
		if !fzfExists() {
			return
		}
		cmd, err := db.SelectFromHistory()
		if !handleError(err, "error selecting from history") {
			return
		}
		processCommand(config, cmd, *flagVerbose)
		os.Exit(0)

	}

	// this is when running grun without arguments (args[0] is always the executable)
	if len(os.Args) > 1 {
		return
	}

	command, err := db.GetDirectoryCommand(cwd)
	if !handleError(err, "error getting directory command") {
		return
	}
	processCommand(config, command, *flagVerbose)
}

func usage() {
	fmt.Fprintln(os.Stdout, `
A lightweight CLI tool for managing files across multiple programming languages.

Temporary path defaults to system tmp unless GRUN_OUTPUT is set in the environment.
  `)
	flag.PrintDefaults()
}

func getSampleConfig() string {
	sample := Config{
		TempDir: filepath.Join(os.TempDir(), APP_NAME),
		LanguageProfilesMap: languageProfiles{
			"py": {
				Exec:    []string{"python3", "$file"},
				Snippet: []string{"# Python Script", "print('Hello, world!')"},
			},
			"go": {
				Exec: []string{"go", "run", "$file"},
				Snippet: []string{
					"package main",
					"import \"fmt\"",
					"func main() {",
					"    fmt.Println(\"Hello, Go!\")",
					"}"},
			},
			"sh": {
				Exec:    []string{"bash", "$file"},
				Snippet: []string{"#!/bin/bash", "echo 'Hello, Shell!'"},
			},
		},
	}

	data, err := json.MarshalIndent(sample, "", "    ")
	if err != nil {
		log.Fatalf("Failed to generate sample config: %v", err)
	}
	return string(data)
}
