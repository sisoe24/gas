package main

import (
	"bufio"
	"crypto/md5"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	_ "modernc.org/sqlite"
)

var ErrNoCommandFound = errors.New("no command found")

type CommandDB struct {
	ID                  string
	Label               string
	Cmd                 string
	Directory           string
	Language            string
	UseInteractiveShell bool
	Status              string
	ExitCode            int
	Timestamp           string
	Env                 string
}

func (c CommandDB) String() string {
	s := fmt.Sprintf("Last Used          : %s\n", c.Timestamp)
	s += fmt.Sprintf("Label              : %s\n", c.Label)
	s += fmt.Sprintf("Exec               : %s\n", c.Cmd)
	s += fmt.Sprintf("Status             : %s\n", c.Status)
	s += fmt.Sprintf("ExitCode           : %d\n", c.ExitCode)
	s += fmt.Sprintf("Language           : %s\n", c.Language)
	s += fmt.Sprintf("Load Shell Profile : %v\n", c.UseInteractiveShell)
	return s
}

func (c CommandDB) GetEnv() []string {
	var env = make([]string, 0)

	for value := range strings.SplitSeq(c.Env, " ") {
		value = strings.TrimSpace(value)
		env = append(env, value)
	}

	return env
}

func GenerateID(c CommandDB) string {
	hash := md5.Sum(fmt.Appendf(nil, "%s%s%s", c.Directory, c.Cmd, c.Env))
	return hex.EncodeToString(hash[:])
}

func NewCommand(dir, cmdStr, label, env string, interactive bool) CommandDB {

	cmdStr = strings.TrimSpace(cmdStr)
	language := filepath.Ext(strings.Split(cmdStr, " ")[0])
	if language != "" {
		// remove dot from extension
		language = language[1:]
	}

	cmd := CommandDB{
		Label:               label,
		Cmd:                 cmdStr,
		UseInteractiveShell: interactive,
		Language:            language,
		Directory:           dir,
		Env:                 env,
	}
	cmd.ID = GenerateID(cmd)

	return cmd

}

type HistoryManager struct {
	db *sql.DB
}

func (h *HistoryManager) Close() error {
	return h.db.Close()
}

func (h *HistoryManager) DeleteAllHistory() error {
	_, err := h.db.Exec("DELETE FROM commands")
	if err != nil {
		return err
	}
	return nil
}

func (h *HistoryManager) DeleteDirectoryHistory(cwd string) error {
	_, err := h.db.Exec("DELETE FROM commands WHERE directory = ?", cwd)
	if err != nil {
		return err
	}
	return nil
}

func (h *HistoryManager) GetDirectoryCommand(cwd string) (CommandDB, error) {
	var command CommandDB

	row := h.db.QueryRow(`
		SELECT * FROM commands WHERE directory = ? ORDER BY timestamp DESC LIMIT 1
	`, cwd)
	err := row.Scan(
		&command.ID,
		&command.Label,
		&command.Cmd,
		&command.Directory,
		&command.Language,
		&command.UseInteractiveShell,
		&command.Status,
		&command.ExitCode,
		&command.Timestamp,
		&command.Env,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return CommandDB{}, errors.New("no match")
		}
		return CommandDB{}, err
	}

	return command, nil
}

func (h *HistoryManager) DeleteCommand(command CommandDB) error {
	_, err := h.db.Exec("DELETE FROM commands WHERE id = ?", command.ID)
	if err != nil {
		return err
	}
	return nil
}

func (h *HistoryManager) GetCommands(query string, args ...any) ([]CommandDB, error) {
	rows, err := h.db.Query(query, args...)
	if err != nil {
		return []CommandDB{}, err
	}
	defer rows.Close()

	commands := make([]CommandDB, 0)

	for rows.Next() {
		var command CommandDB
		err := rows.Scan(
			&command.ID,
			&command.Label,
			&command.Cmd,
			&command.Directory,
			&command.Language,
			&command.UseInteractiveShell,
			&command.Status,
			&command.ExitCode,
			&command.Timestamp,
			&command.Env,
		)
		if err != nil {
			return []CommandDB{}, err
		}
		commands = append(commands, command)
	}

	if len(commands) == 0 {
		return []CommandDB{}, ErrNoCommandFound
	}

	return commands, nil

}

func (h *HistoryManager) FindFromLabel(cwd, label string) (CommandDB, error) {
	commands, err := h.GetCommands(`
		SELECT * FROM commands WHERE label = ? ORDER BY timestamp DESC
	`, label)
	if err != nil {
		return CommandDB{}, err
	}

	// first we check if we have a label in the current directory.
	// if not, we return the first matching item
	for _, command := range commands {
		if command.Directory == cwd {
			return command, nil
		}
	}

	return commands[0], nil
}

func (h *HistoryManager) DeleteMultipleCommands(columnName string, values []string) error {
	// Create placeholders for the query (?, ?, ?, etc.)
	placeholders := make([]string, len(values))
	for i := range placeholders {
		placeholders[i] = "?"
	}

	// Convert []string to []interface{} for Exec
	args := make([]any, len(values))
	for i, id := range values {
		args[i] = id
	}

	query := fmt.Sprintf(
		"DELETE FROM commands WHERE %s IN (%s)",
		columnName, strings.Join(placeholders, ","),
	)
	_, err := h.db.Exec(query, args...)
	return err
}

func (h *HistoryManager) RemoveDirectoryCommand() error {
	rows, err := h.db.Query(`
		SELECT DISTINCT directory FROM commands ORDER BY timestamp DESC
	`)
	if err != nil {
		return err
	}

	defer rows.Close()
	directories := make([]string, 0)
	for rows.Next() {
		dir := ""
		err := rows.Scan(&dir)
		if err != nil {
			return err
		}
		directories = append(directories, dir)
	}

	var sb strings.Builder
	sb.WriteString("Index | Directory\n")
	sb.WriteString("──────────────────────────────────────────\n")

	for i, dir := range directories {
		sb.WriteString(fmt.Sprintf("%-5d | %s\n", i, dir))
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
		return err
	}
	result := strings.TrimSpace(string(output))

	dirs := make([]string, 0)
	for line := range strings.SplitSeq(result, "\n") {
		dirs = append(dirs, strings.Split(line, "| ")[1])
	}
	return h.DeleteMultipleCommands("directory", dirs)
}

func (h *HistoryManager) RemoveCommand(cwd string) error {
	commands, err := h.GetCommands(`
		SELECT * FROM commands WHERE directory = ? ORDER BY timestamp DESC`, cwd,
	)
	if err != nil {
		return err
	}

	var sb strings.Builder

	sb.WriteString("Index | Label      | Lang | Shell | Timestamp           | Command\n")
	sb.WriteString("─────────────────────────────────────────────────────────\n")

	for i, cmd := range commands {
		s := fmt.Sprintf("%-5d | %-10s | %-4s | %-5v | %s | %s\x00%s\n",
			i,
			cmd.Label,
			cmd.Language,
			cmd.UseInteractiveShell,
			cmd.Timestamp,
			cmd.Cmd,
			cmd.ID,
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
		return err
	}

	result := strings.TrimSpace(string(output))

	ids := make([]string, 0)
	for line := range strings.SplitSeq(result, "\n") {
		ids = append(ids, strings.Split(line, "\x00")[1])
	}

	return h.DeleteMultipleCommands("id", ids)
}

func selectCommand(commands []CommandDB) (CommandDB, error) {
	var sb strings.Builder
	sb.WriteString("Index  Label    Command\n")
	sb.WriteString("──────────────────────────────────────────\n")

	for i, cmd := range commands {
		label := cmd.Label
		if label == "" {
			label = "-"
		}

		commandString := filepath.Join(cmd.Directory, cmd.Cmd)
		if cmd.Language == "" {
			commandString = fmt.Sprintf("'%s %s'", cmd.Directory, cmd.Cmd)
		}
		sb.WriteString(fmt.Sprintf("%-6d %-8s %s\n", i, label, commandString))
	}

	cmd := exec.Command(
		"fzf", "--wrap", "--header-lines=2",
		"--height=100%", "--border", "--ansi",
		"--prompt", "Choose Command → ",
	)

	cmd.Stdin = strings.NewReader(sb.String())
	cmd.Stderr = os.Stderr

	output, err := cmd.Output()
	if err != nil {
		return CommandDB{}, err
	}

	strIndex := strings.Split(strings.TrimSpace(string(output)), " ")[0]
	intIndex, err := strconv.Atoi(strIndex)
	if err != nil || intIndex < 0 || intIndex >= len(commands) {
		return CommandDB{}, err
	}

	return commands[intIndex], nil

}

func (h *HistoryManager) SelectFromHistory() (CommandDB, error) {
	commands, err := h.GetCommands("SELECT * FROM commands ORDER BY timestamp DESC")
	if err != nil {
		return CommandDB{}, err
	}
	return selectCommand(commands)
}

func (h *HistoryManager) SelectFromDirectory(cwd string) (CommandDB, error) {
	commands, err := h.GetCommands(`
		SELECT * FROM commands WHERE directory = ? ORDER BY timestamp DESC
	`, cwd)
	if err != nil {
		return CommandDB{}, err
	}
	return selectCommand(commands)

}

func (h *HistoryManager) EditCommand() (CommandDB, error) {
	command, err := h.SelectFromHistory()
	if err != nil {
		return CommandDB{}, err
	}

	isFeatureEnabled := "0"
	if command.UseInteractiveShell {
		isFeatureEnabled = "1"
	}

	fields := map[string]map[string]string{
		"Label": {
			"type": "(string)", "value": command.Label,
		},
		"Exec": {
			"type": "(string)", "value": command.Cmd,
		},
		"Language": {
			"type": "(string)", "value": command.Language,
		},
		"Directory": {
			"type": "(string)", "value": command.Directory,
		},
		"Env": {
			"type": "(string)", "value": command.Env,
		},
		"Load Shell Profile": {
			"type": "(int 1|0)", "value": isFeatureEnabled,
		},
	}

	// items are not sorted
	for k, v := range fields {
		fmt.Printf("%s %s (current [%s]): ", k, v["type"], v["value"])
		reader := bufio.NewReader(os.Stdin)

		text, _ := reader.ReadString('\n')
		if strings.TrimSpace(text) == "" {
			text = fields[k]["value"]
		}

		fields[k]["value"] = strings.TrimSpace(text)
	}

	command.Label = fields["Label"]["value"]
	command.Cmd = fields["Exec"]["value"]
	command.Directory = fields["Directory"]["value"]
	command.Language = fields["Language"]["value"]
	command.Env = fields["Env"]["value"]
	command.UseInteractiveShell = fields["Load Shell Profile"]["value"] == "1"
	command.ID = GenerateID(command)

	h.UpsertCommand(command)

	return command, err

}

func (h *HistoryManager) UpdateCommandTimestamp(command CommandDB) error {
	_, err := h.db.Exec(`
		UPDATE commands SET timestamp = datetime('now') where id = ?
	`, command.ID)
	if err != nil {
		return err
	}
	return nil
}

// UpsertCommand inserts a new command into the database or replaces an existing one
// with the same ID.
func (h *HistoryManager) UpsertCommand(command CommandDB) (CommandDB, error) {
	_, err := h.db.Exec(`
	INSERT OR REPLACE INTO commands 
		(id, label, cmd, directory, language, use_interactive_shell, status, exit_code, env) 
	VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`,
		command.ID,
		command.Label,
		command.Cmd,
		command.Directory,
		command.Language,
		command.UseInteractiveShell,
		command.Status,
		command.ExitCode,
		command.Env,
	)

	if err != nil {
		return CommandDB{}, err
	}

	return command, nil
}

// OpenGrunDatabase initializes a SQLite database for command history.
//
// Parameters:
//   - dbPath: Path to the SQLite database.
//
// Returns:
//   - *HistoryManager on success.
//   - error on failure.
func OpenGrunDatabase(dbPath string) (*HistoryManager, error) {

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS commands (
			id TEXT PRIMARY KEY,
			label TEXT,
			cmd TEXT NOT NULL,
			directory TEXT NOT NULL,
			language TEXT,
			use_interactive_shell INTEGER,
			status TEXT,
			exit_code INTEGER,
			timestamp TEXT DEFAULT (datetime('now')) NOT NULL,
			env TEXT
		);
		CREATE INDEX IF NOT EXISTS idx_commands_timestamp ON commands(timestamp);
		CREATE INDEX IF NOT EXISTS idx_commands_directory ON commands(directory);
		CREATE INDEX IF NOT EXISTS idx_commands_label ON commands(label) WHERE label IS NOT NULL AND label != '';
	`)
	if err != nil {
		return nil, err
	}

	return &HistoryManager{db: db}, nil
}
