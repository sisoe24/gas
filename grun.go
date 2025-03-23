package main

import (
	"bytes"
	"cmp"
	"crypto/md5"
	"embed"
	"encoding/hex"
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
	"strconv"
	"strings"
	"time"
)

//go:embed grun.json
var embeddedConfig embed.FS

const (
	APP_NAME         = "grun"
	CONFIG_FILE_NAME = "grun.json"
	TEMP_FILE_NAME   = "grun-tmp"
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

func openEditor(file string) {
	editor := getEnv("EDITOR", "GRUN_EDITOR")

	cmd := exec.Command(editor, file)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		log.Fatal(err)
	}
}

func toUnixPath(path string) string {
	if runtime.GOOS != "windows" {
		return path
	}

	// on windows wsl, we need to convert windows path to unix
	// but we only want to convert a path like string
	cmds := []string{}
	for _, arg := range strings.Fields(path) {
		if fileExists(arg) {
			arg = strings.ReplaceAll(path, "\\", "/")
		}
		cmds = append(cmds, arg)
	}
	return strings.Join(cmds, " ")
}

func getShellConfig(command string, isInteractive bool) shellConfig {
	var shellPath string
	var cmdArgs []string

	shellPath = getEnv("SHELL", "GRUN_SHELL")

	switch {
	case strings.Contains(shellPath, "pwsh"), strings.Contains(shellPath, "powershell"):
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

type languageProfile struct {
	Exec    []string `json:"exec"`
	Snippet []string `json:"snippet"`
}

type languageProfiles map[string]languageProfile

type Config struct {
	TempDir             string           `json:"tempDir"`
	LanguageProfilesMap languageProfiles `json:"languages"`
	HistoryFilePath     string           `json:"historyPath"`
	history             *commandHistoryMap
}

func (c *Config) ReadHistory() *commandHistoryMap {
	f, err := os.ReadFile(c.HistoryFilePath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			c.history = &commandHistoryMap{}
			return c.history
		}
		log.Fatalf("cannot read history: %v", err)
	}

	err = json.Unmarshal(f, &c.history)
	if err != nil {
		log.Fatalf("cannot unmarshal history: %v", err)
	}

	return c.history
}

func (c *Config) SaveHistory() {
	data, err := json.MarshalIndent(c.history, "", "    ")
	if err != nil {
		log.Fatalf("cannot marshal history: %v", err)
	}

	err = os.WriteFile(c.HistoryFilePath, data, 0644)
	if err != nil {
		log.Println("error. failed to write history: %w", err)
	}
}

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

func loadConfig(configRoot string, defaultConfig []byte) Config {
	configPath := filepath.Join(configRoot, CONFIG_FILE_NAME)

	config := Config{}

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

	if config.HistoryFilePath == "" {
		config.HistoryFilePath = filepath.Join(configRoot, "history.json")
	}

	if !fileExists(config.HistoryFilePath) {
		config.history = &commandHistoryMap{}
		config.SaveHistory()
	}

	// Allow environment variables to override json
	if envTemp := os.Getenv("GRUN_TEMP_DIR"); envTemp != "" {
		config.TempDir = envTemp
	}

	if envHistory := os.Getenv("GRUN_HISTORY_PATH"); envHistory != "" {
		config.HistoryFilePath = envHistory
	}

	if err := os.MkdirAll(config.TempDir, 0755); err != nil {
		log.Fatalf("error creating temporary directory: %v", err)
	}

	return config
}

type Command struct {
	dir                 string
	Label               string `json:"label"`
	Cmd                 string `json:"cmd"`
	Language            string `json:"language"`
	UseInteractiveShell bool   `json:"useInteractiveShell"`
	Timestamp           int64  `json:"timestamp"`
}

type commandHistoryMap map[string]map[string]Command

func (c *Command) ID() string {
	hash := md5.Sum(fmt.Appendf(nil, "%s%s", c.dir, c.Cmd))
	return hex.EncodeToString(hash[:])
}

func (c *Command) Update(commandHistory *commandHistoryMap) error {
	if c.dir == "" {
		return errors.New("error: command directory is empty")
	}

	var language string

	if c.Language != "" {
		language = filepath.Ext(strings.Split(c.Cmd, " ")[0])[1:]
	}

	c.Timestamp = time.Now().UnixNano()
	c.Language = language

	if _, ok := (*commandHistory)[c.dir]; !ok {
		(*commandHistory)[c.dir] = map[string]Command{}
	}

	(*commandHistory)[c.dir][c.ID()] = *c
	return nil
}

func (c Command) String() string {
	t := time.Unix(0, c.Timestamp)
	s := fmt.Sprintf("Last Used          : %s\n", t.Format("2006-01-02 15:04:05"))
	s += fmt.Sprintf("Label              : %s\n", c.Label)
	s += fmt.Sprintf("Exec               : %s\n", c.Cmd)
	s += fmt.Sprintf("Language           : %v\n", c.Language)
	s += fmt.Sprintf("Load Shell Profile : %v\n", c.UseInteractiveShell)
	return s
}

func createTempFile(language languageProfile, tmpdir, ext, label string) (string, error) {
	time := time.Now().Format("20060102_150405")

	var fileName string
	if label == "" {
		fileName = fmt.Sprintf("%s-%s-*.%s", TEMP_FILE_NAME, time, ext)
	} else {
		fileName = fmt.Sprintf("%s-%s-%s-*.%s", TEMP_FILE_NAME, time, label, ext)
	}

	file, err := os.CreateTemp(tmpdir, fileName)
	if err != nil {
		return "", err
	}

	for _, line := range language.Snippet {
		file.WriteString(line + "\n")
	}

	defer file.Close()

	return strings.TrimSpace(file.Name()), nil
}

func getTempFiles(tmpdir string) []string {
	entries, err := os.ReadDir(tmpdir)
	if err != nil {
		log.Fatal(err)
	}

	var tmpFiles []string

	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasPrefix(name, TEMP_FILE_NAME) {
			continue
		}

		tmpFiles = append(tmpFiles, filepath.Join(tmpdir, name))
	}

	return tmpFiles
}

func deleteTempFiles(files []string) {
	for _, file := range files {
		if err := os.Remove(file); err != nil {
			fmt.Fprintf(os.Stderr, "error deleting file %v\n", err)
			continue
		}
	}
	fmt.Println("Done")
}

func selectTempFile(files []string) (string, error) {
	var b strings.Builder
	for _, file := range files {
		b.WriteString(fmt.Sprintf("%s\x00%s\n", filepath.Base(file), file))
	}

	if b.String() == "" {
		return "", errors.New("no recent files")
	}

	cmd := exec.Command(
		"fzf", "--wrap",
		"--delimiter", "\\x00", "--with-nth", "1",
		"--preview", "bat --color=always {2}",
		"--preview-window", "up",
		"--height", "100%", "--border", "--ansi",
		"--prompt", "🔍 ",
	)

	cmd.Stdin = strings.NewReader(b.String())
	cmd.Stderr = os.Stderr

	output, err := cmd.Output()
	if err != nil {
		return "", err
	}

	file := bytes.Split(output, []byte{0x00})[1]
	return strings.TrimSpace(string(file)), nil
}

func getDirectoryCommand(directory string, commands *commandHistoryMap) (Command, error) {
	cmds, ok := (*commands)[directory]
	if !ok {
		return Command{}, errors.New("no command matching current directory")
	}

	var t int64
	var latestCommand Command

	for _, cmd := range cmds {
		if cmd.Timestamp > t {
			t = cmd.Timestamp
			latestCommand = cmd
		}
	}
	latestCommand.dir = directory

	return latestCommand, nil
}

func selectCommand(commands []Command) Command {
	if len(commands) == 0 {
		fmt.Println("No stored commands available.")
		os.Exit(0)
	}

	var sb strings.Builder
	sb.WriteString("Index  Label    Command\n")
	sb.WriteString("──────────────────────────────────────────\n")

	for i, cmd := range commands {
		label := cmd.Label
		if label == "" {
			label = "-"
		}

		commandString := filepath.Join(cmd.dir, cmd.Cmd)
		if cmd.Language == "" {
			commandString = fmt.Sprintf("'%s %s'", cmd.dir, cmd.Cmd)
		}
		sb.WriteString(fmt.Sprintf("%-6d %-8s %s\n", i, label, commandString))
	}

	cmd := exec.Command(
		"fzf", "--wrap", "--header-lines=2",
		"--height=100%", "--border", "--ansi",
		"--prompt", "🏃 Choose Command → ",
	)

	cmd.Stdin = strings.NewReader(sb.String())
	cmd.Stderr = os.Stderr

	output, err := cmd.Output()
	if err != nil {
		fmt.Println("Command selection cancelled.")
		os.Exit(1)
	}

	strIndex := strings.Split(strings.TrimSpace(string(output)), " ")[0]
	intIndex, err := strconv.Atoi(strIndex)
	if err != nil || intIndex < 0 || intIndex >= len(commands) {
		fmt.Println("Invalid selection.")
		os.Exit(1)
	}

	return commands[intIndex]
}

func sortCommands(commands []Command) {
	slices.SortFunc(commands, func(a, b Command) int {
		return cmp.Compare(b.Timestamp, a.Timestamp)
	})
}

func sortHistory(history *commandHistoryMap) []Command {
	commands := make([]Command, 0, len(*history))

	for dir, cmds := range *history {
		for _, cmd := range cmds {
			cmd.dir = dir
			commands = append(commands, cmd)
		}
	}

	sortCommands(commands)

	return commands
}

func sortDirectoryCommands(history *commandHistoryMap, directory string) []Command {
	commands := make([]Command, 0, len(*history))

	for _, cmd := range (*history)[directory] {
		cmd.dir = directory
		commands = append(commands, cmd)
	}

	sortCommands(commands)

	return commands
}

func executeLanguageCommand(
	language languageProfile,
	command Command,
	tempDir string,
	verbose bool,
) {
	fileCmd := filepath.Join(command.dir, command.Cmd)
	fmt.Printf("fileCmd: %v\n", fileCmd)

	replacePlaceholders := map[string]string{
		"$file":    fileCmd,
		"$tempdir": tempDir,
	}

	execString := strings.Join(language.Exec, " ")
	for placeholder, value := range replacePlaceholders {
		execString = strings.ReplaceAll(execString, placeholder, value)
	}

	shellOpt := getShellConfig(execString, command.UseInteractiveShell)

	cmd := exec.Command(shellOpt.path, shellOpt.args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if verbose {
		fmt.Printf("%s: %s\n", APP_NAME, cmd)
	}

	if err := cmd.Run(); err != nil {
		log.Fatalf("error executing command: %v", err)
	}
}

func executeShellCommand(command Command, verbose bool) {
	shellOpt := getShellConfig(command.Cmd, command.UseInteractiveShell)

	os.Chdir(command.dir)
	cmd := exec.Command(shellOpt.path, shellOpt.args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if verbose {
		fmt.Printf("%s: %s\n", APP_NAME, cmd)
	}

	if err := cmd.Run(); err != nil {
		log.Fatalf("error executing command: %v", err)
	}
}

func removeDirectory(config Config) {
	if !fileExists(config.HistoryFilePath) {
		return
	}

	var sb strings.Builder
	sb.WriteString("Index | Directory\n")
	sb.WriteString("──────────────────────────────────────────\n")

	i := 0
	for k := range *config.history {
		sb.WriteString(fmt.Sprintf("%-5d | %s\n", i, k))
		i++
	}

	cmd := exec.Command(
		"fzf", "--wrap", "-m", "--header-lines=2",
		"--height", "100%", "--border", "--ansi",
		"--prompt", "🔍 ",
	)

	cmd.Stdin = strings.NewReader(sb.String())
	cmd.Stderr = os.Stderr

	output, err := cmd.Output()
	if err != nil {
		log.Fatal(err)
	}

	result := strings.TrimSpace(string(output))
	for selection := range strings.SplitSeq(result, "\n") {
		dir := strings.Split(selection, "| ")[1]
		delete(*config.history, dir)
	}

	config.SaveHistory()
	fmt.Println("Done")
}

func removeCommand(config Config, directory string) {
	if !fileExists(config.HistoryFilePath) {
		return
	}

	dirCommands, ok := (*config.history)[directory]
	if !ok {
		log.Fatal("Current directory has no commands")
	}

	var sb strings.Builder
	sb.WriteString("Index | Label      | Lang | Shell | Timestamp           | Command\n")
	sb.WriteString("─────────────────────────────────────────────────────────\n")

	i := 0
	for id, cmd := range dirCommands {
		s := fmt.Sprintf("%-5d | %-10s | %-4s | %-5v | %s | %s\x00%s\n",
			i,
			cmd.Label,
			cmd.Language,
			cmd.UseInteractiveShell,
			time.Unix(0, cmd.Timestamp).Format("2006-01-02 15:04:05"),
			cmd.Cmd,
			id,
		)
		sb.WriteString(s)
		i++
	}

	cmd := exec.Command(
		"fzf", "--wrap", "-m", "--header-lines=2",
		"--delimiter", "\\x00", "--with-nth", "1",
		"--height", "100%", "--border", "--ansi",
		"--prompt", "🔍 ",
	)

	cmd.Stdin = strings.NewReader(sb.String())
	cmd.Stderr = os.Stderr

	output, err := cmd.Output()
	if err != nil {
		log.Fatal(err)
	}

	id := strings.TrimSpace(string(bytes.Split(output, []byte{0x00})[1]))
	delete(dirCommands, id)
	config.SaveHistory()

	fmt.Println("Done")
}

func deleteHistory(historyFilePath string) {
	if !fileExists(historyFilePath) {
		return
	}
	os.Remove(historyFilePath)
	fmt.Println("Done")
}

func processCommand(config Config, command Command, verbose bool) {
	if command.Language != "" {
		language := config.LanguageProfilesMap[command.Language]
		executeLanguageCommand(language, command, config.TempDir, verbose)
	} else {
		executeShellCommand(command, verbose)
	}

	command.Update(config.history)
	config.SaveHistory()
}

func resolveCommand(
	config Config,
	dir, cmdStr, label string,
	interactive bool,
) Command {
	cmdStr = strings.TrimSpace(cmdStr)

	for dir, cmds := range *config.history {
		for _, cmd := range cmds {
			if cmd.Label != "" && cmd.Label == cmdStr {
				cmd.dir = dir
				return cmd
			}
		}
	}

	lang := filepath.Ext(strings.Split(cmdStr, " ")[0])
	if lang != "" {
		// remove dot from extension
		lang = lang[1:]
	}

	return Command{
		Label:               label,
		Cmd:                 cmdStr,
		UseInteractiveShell: interactive,
		Language:            lang,
		dir:                 dir,
	}
}

func main() {
	var (
		// UTILS
		verbose         = flag.Bool("v", false, "Show execution commands")
		listLanguages   = flag.Bool("list-languages", false, "List all supported language commands")
		sampleConfigCmd = flag.Bool("sample-config", false, "Print a sample config.json")
		labelFlag       = flag.String("label", "", "Optional label for commands or files")

		// RUN COMMANDS
		runCmd             = flag.String("run", "", "Execute a script")
		addCmd             = flag.String("add", "", "Adds the command to the history without executing")
		interactiveFlag    = flag.Bool("int", false, "Flags the command to load the interactive shell ($SHELL -i).")
		showLastFlag       = flag.Bool("last", false, "Show the last command in the current directory")
		selectFromDir      = flag.Bool("select", false, "Select and execute a command from the directory list")
		selectFromHistory  = flag.Bool("history", false, "Select and execute a command from the full history")
		removeDirectoryCmd = flag.Bool("remove-directory", false, "Reset and delete stored commands file")
		removeCommandCmd   = flag.Bool("remove-command", false, "Reset and delete stored commands file")
		clearHistory       = flag.Bool("clear-all", false, "Reset and delete stored commands file")
		editHistoryCmd     = flag.Bool("edit", false, "Open history.json into $EDITOR")

		// TEMP FILES
		// TODO: flag for user defined temp file name
		newTempFileCmd     = flag.String("new", "", "Create a new temporary file for the specified language")
		outputDirCmd       = flag.String("out", "", "Specify an output directory for the temporary file")
		selectTempFileCmd  = flag.Bool("list-temp", false, "Select recently created temporary file")
		deleteAllTempFiles = flag.Bool("clear-temp", false, "Delete all temporary files")
		showTempDirCmd     = flag.Bool("show-temp-dir", false, "Show the temporary file directory path")
	)

	flag.Usage = usage
	flag.Parse()

	flagArgs := ""
	for _, arg := range flag.Args() {
		if flag.Lookup(arg[1:]) != nil {
			break
		}
		flagArgs += " " + arg
	}

	defaultConfig, err := embeddedConfig.ReadFile(CONFIG_FILE_NAME)
	if err != nil {
		log.Fatalf("Error loading embedded %s: %v", CONFIG_FILE_NAME, err)
	}

	configRoot := getConfigDir()
	config := loadConfig(configRoot, defaultConfig)

	cwd, err := os.Getwd()
	if err != nil {
		log.Fatal(err)
	}

	var outputTempDir string

	if *outputDirCmd != "" {
		outputTempDir = *outputDirCmd
	} else {
		outputTempDir = config.TempDir
	}

	history := config.ReadHistory()

	switch {
	// UTILS
	case *sampleConfigCmd:
		fmt.Println(getSampleConfig())
		os.Exit(0)

	case *listLanguages:
		for k, v := range config.LanguageProfilesMap {
			padding := strings.Repeat(" ", 5-len(k))
			fmt.Printf("%s%s: %s\n", k, padding, strings.Join(v.Exec, " "))
		}
		os.Exit(0)

	// TEMP FILES
	case *deleteAllTempFiles:
		deleteTempFiles(getTempFiles(config.TempDir))
		os.Exit(0)

	case *showTempDirCmd:
		fmt.Println(outputTempDir)
		os.Exit(0)

	case *selectTempFileCmd:
		file, err := selectTempFile(getTempFiles(config.TempDir))
		if err != nil {
			log.Fatal(err)
		}
		openEditor(file)
		os.Exit(0)

	case *newTempFileCmd != "":
		ext := *newTempFileCmd
		lang, ok := config.LanguageProfilesMap[ext]
		if !ok {
			log.Fatalf("Invalid language: %s. Run grun -list-languages for more info.\n", ext)
		}
		file, err := createTempFile(lang, outputTempDir, ext, *labelFlag)
		if err != nil {
			log.Fatal(err)
		}
		openEditor(file)
		os.Exit(0)

	// RUN COMMANDS
	case *showLastFlag:
		command, err := getDirectoryCommand(cwd, history)
		if err != nil {
			fmt.Printf("err: %v\n", err)
			return
		}
		fmt.Print(command)
		os.Exit(0)

	case *clearHistory:
		deleteHistory(config.HistoryFilePath)
		os.Exit(0)

	case *editHistoryCmd:
		openEditor(config.HistoryFilePath)

	case *removeCommandCmd:
		removeCommand(config, cwd)
		os.Exit(0)

	case *removeDirectoryCmd:
		removeDirectory(config)
		os.Exit(0)

	case *addCmd != "":
		command := resolveCommand(
			config,
			cwd,
			*addCmd+flagArgs,
			*labelFlag,
			*interactiveFlag,
		)
		command.Update(config.history)
		config.SaveHistory()

	case *runCmd != "":
		command := resolveCommand(
			config,
			cwd,
			*runCmd+flagArgs,
			*labelFlag,
			*interactiveFlag,
		)
		processCommand(config, command, *verbose)
		os.Exit(0)

	case *selectFromDir:
		command := selectCommand(sortDirectoryCommands(history, cwd))
		processCommand(config, command, *verbose)
		os.Exit(0)

	case *selectFromHistory:
		command := selectCommand(sortHistory(history))
		processCommand(config, command, *verbose)
		os.Exit(0)

	}

	// arg[0] is always the current bin. if there are more, we terminate
	if len(os.Args) > 1 {
		return
	}

	command, err := getDirectoryCommand(cwd, history)
	if err != nil {
		fmt.Printf("err: %v\n", err)
		return
	}

	processCommand(config, command, *verbose)
}

func usage() {
	fmt.Fprintln(os.Stdout, `
A lightweight CLI tool for managing temporary files across multiple programming languages.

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
				Exec:    []string{"go", "run", "$file"},
				Snippet: []string{"package main", "import \"fmt\"", "func main() {", "    fmt.Println(\"Hello, Go!\")", "}"},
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
