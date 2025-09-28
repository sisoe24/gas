package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const (
	APP_NAME      = "gas"
	DB_FILE_NAME  = "gas.sqlite"
	DB_TABLE_NAME = "history"
)

func requestConfirmation() bool {
	fmt.Printf("Are you sure? y/n\n")
	reader := bufio.NewReader(os.Stdin)
	text, _ := reader.ReadString('\n')
	return strings.TrimSpace(text) == "y"
}

// loadEnvSetting retrieves the value of `key` or falls back to `fallback`.
// Logs a fatal error if neither is set or empty.
func loadEnvSetting(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		value = os.Getenv(fallback)
		if value == "" {
			log.Fatalf("error: %s or %s not set.", key, fallback)
		}
	}
	return value
}

// openEditor opens a file in the editor specified by "EDITOR" or "GAS_EDITOR".
func openEditor(file string) {
	editor := loadEnvSetting("EDITOR", "GAS_EDITOR")

	cmd := exec.Command(editor, file)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		log.Fatal(err)
	}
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

// getConfigDir returns the app's config directory, creating it if needed.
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

func fzfExists() bool {
	if _, err := exec.LookPath("fzf"); err == nil {
		return true
	}
	fmt.Fprintf(os.Stderr, "fzf is not found in PATH\n")
	return false
}

func main() {
	var (
		// UTILS
		flagVerbose = flag.Bool("v", false, "Show execution commands")
		flagPathDB  = flag.Bool("db-path", false, "Show database table name")
		flagTableDB = flag.Bool("db-table", false, "Show database path")
		flagLabel   = flag.String("label", "", "Optional label for commands (example: -label mycmd)")

		// RUN COMMANDS
		actionAdd       = flag.String("add", "", "Add command to history without executing (example: -add='echo hi')")
		actionRun       = flag.String("run", "", "Execute a command (example: -run='ls -la')")
		actionBrowse    = flag.Bool("browse", false, "Browse and manage commands from current directory")
		actionBrowseAll = flag.Bool("browse-all", false, "Browse and manage commands from all directories")
		actionShowLast  = flag.Bool("last", false, "Show last command in current directory")

		// DELETE COMMANDS
		actionDeleteAll = flag.Bool("delete-all-commands", false, "Delete all stored commands")
		actionDeleteDir = flag.Bool("delete-directory-commands", false, "Delete all commands from current directory")

		// COMMAND OPTIONS
		flagShell = flag.Bool("shell", false, "Use interactive shell ($SHELL -i)")
		flagEnv   = flag.String("env", "", "Save environment variables for the command (example: -env FOO=bar)")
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

	dbFilePath := os.Getenv("GAS_DB_PATH")
	if dbFilePath == "" {
		dbFilePath = filepath.Join(getConfigDir(), DB_FILE_NAME)
	}

	db, err := OpenDB(dbFilePath)
	if err != nil {
		log.Fatalf("error opening the database: %v\n", err)
	}
	defer db.Close()

	cwd, err := os.Getwd()
	if err != nil {
		log.Fatalf("error getting current working directory: %v\n", err)
	}

	switch {

	case *flagPathDB:
		fmt.Println(dbFilePath)
		os.Exit(0)

	case *flagTableDB:
		fmt.Println(DB_TABLE_NAME)
		os.Exit(0)

	case *actionShowLast:
		command, err := db.GetDirectoryCommand(cwd)
		if !handleError(err, "error getting directory command") {
			return
		}
		fmt.Print(command)
		os.Exit(0)

	case *actionDeleteAll:
		fmt.Println("This will clear the entire history.")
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

	case *actionDeleteDir:
		fmt.Println("This will clear all the commands for the current directory.")
		if !requestConfirmation() {
			fmt.Println("Abort")
			os.Exit(0)
			return
		}
		err := db.DeleteDirectoryHistory(cwd)
		if err != nil {
			log.Fatalf("error deleting directory from history: %v\n", err)
		}
		fmt.Println("History cleaned.")
		os.Exit(0)

	case *actionAdd != "":
		cmd := NewCommand(
			cwd,
			*actionAdd+flagArgs,
			*flagLabel,
			*flagEnv,
			*flagShell,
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
				*flagShell,
			)
			record, err = db.UpsertCommand(cmd)
			if err != nil {
				log.Fatalf("error inserting command: %v\n", err)
			}
		}

		processCommand(*db, record, *flagVerbose)
		os.Exit(0)

	case *actionBrowse:
		if !fzfExists() {
			return
		}
		for {
			cmd, action, err := Browse(db, cwd)
			if !handleError(err, "error browsing commands") {
				return
			}

			handleBrowseAction(db, cmd, action, *flagVerbose)

			// If action was run, exit. For other actions, continue browsing
			if action == "run" || action == "ctrl-y" {
				break
			}
		}
		os.Exit(0)

	case *actionBrowseAll:
		if !fzfExists() {
			return
		}
		for {
			cmd, action, err := BrowseAll(db)
			if !handleError(err, "error browsing all commands") {
				return
			}

			handleBrowseAction(db, cmd, action, *flagVerbose)

			// If action was run, exit. For other actions, continue browsing
			if action == "run" || action == "ctrl-y" {
				break
			}
		}
		os.Exit(0)
	}

	// case *actionPickAll:
	// 	if !fzfExists() {
	// 		return
	// 	}
	// 	cmd, err := db.SelectFromHistory()
	// 	if !handleError(err, "error selecting from history") {
	// 		return
	// 	}
	// 	processCommand(*db, cmd, *flagVerbose)
	// 	os.Exit(0)
	// }

	// // case *actionEdit:
	// // 	if !fzfExists() {
	// // 		return
	// // 	}
	// // 	_, err := db.EditCommand()
	// // 	if !handleError(err, "error editing command") {
	// // 		return
	// // 	}
	// // 	fmt.Println("Command edited.")
	// // 	os.Exit(0)

	// // case *actionDeleteCmd:
	// // 	if !fzfExists() {
	// // 		return
	// // 	}
	// // 	err := db.RemoveCommand(cwd)
	// // 	if !handleError(err, "error removing command") {
	// // 		return
	// // 	}
	// // 	fmt.Println("Command removed.")
	// // 	os.Exit(0)

	// // case *actionRemoveDirs:
	// // 	if !fzfExists() {
	// // 		return
	// // 	}
	// // 	err := db.RemoveDirectoryCommand()
	// // 	if !handleError(err, "error removing directory") {
	// // 		return
	// // 	}
	// // 	fmt.Println("Directory removed.")
	// // 	os.Exit(0)

	// when running gas without arguments (args[0] is always the executable)
	if len(os.Args) > 1 {
		return
	}

	command, err := db.GetDirectoryCommand(cwd)
	if !handleError(err, "error getting directory command") {
		return
	}

	processCommand(*db, command, *flagVerbose)
}

func usage() {
	fmt.Fprintln(os.Stdout, `
	# TODO ADD USAGE
  `)
	flag.PrintDefaults()
}
