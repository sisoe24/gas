package main

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"

	_ "modernc.org/sqlite"
)

var ErrNoCommandFound = errors.New("no command found")

type DatabaseHistory struct {
	db *sql.DB
}

func (h *DatabaseHistory) Close() error {
	return h.db.Close()
}

func (h *DatabaseHistory) DeleteAllHistory() error {
	_, err := h.db.Exec("DELETE FROM history")
	if err != nil {
		return err
	}
	return nil
}

func (h *DatabaseHistory) DeleteDirectoryHistory(cwd string) error {
	_, err := h.db.Exec("DELETE FROM history WHERE directory = ?", cwd)
	if err != nil {
		return err
	}
	return nil
}

func (h *DatabaseHistory) GetDirectoryCommand(cwd string) (TaskCommand, error) {
	var command TaskCommand

	row := h.db.QueryRow(`
		SELECT * FROM history WHERE directory = ? ORDER BY timestamp DESC LIMIT 1
	`, cwd)
	err := row.Scan(
		&command.ID,
		&command.Label,
		&command.Cmd,
		&command.Directory,
		&command.UseInteractiveShell,
		&command.Status,
		&command.ExitCode,
		&command.Timestamp,
		&command.Env,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return TaskCommand{}, errors.New("no match")
		}
		return TaskCommand{}, err
	}

	return command, nil
}

func (h *DatabaseHistory) DeleteCommand(command TaskCommand) error {
	_, err := h.db.Exec("DELETE FROM history WHERE id = ?", command.ID)
	if err != nil {
		return err
	}
	return nil
}

func (h *DatabaseHistory) GetCommands(query string, args ...any) ([]TaskCommand, error) {
	rows, err := h.db.Query(query, args...)
	if err != nil {
		return []TaskCommand{}, err
	}
	defer rows.Close()

	commands := make([]TaskCommand, 0)

	for rows.Next() {
		var command TaskCommand
		err := rows.Scan(
			&command.ID,
			&command.Label,
			&command.Cmd,
			&command.Directory,
			&command.UseInteractiveShell,
			&command.Status,
			&command.ExitCode,
			&command.Timestamp,
			&command.Env,
		)
		if err != nil {
			return []TaskCommand{}, err
		}
		commands = append(commands, command)
	}

	if len(commands) == 0 {
		return []TaskCommand{}, ErrNoCommandFound
	}

	return commands, nil

}

func (h *DatabaseHistory) FindFromLabel(cwd, label string) (TaskCommand, error) {
	commands, err := h.GetCommands(`
		SELECT * FROM history WHERE label = ? ORDER BY timestamp DESC
	`, label)
	if err != nil {
		return TaskCommand{}, err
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

func (h *DatabaseHistory) DeleteMultipleCommands(columnName string, values []string) error {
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
		"DELETE FROM history WHERE %s IN (%s)",
		columnName, strings.Join(placeholders, ","),
	)
	_, err := h.db.Exec(query, args...)
	return err
}

func (h *DatabaseHistory) RemoveDirectoryCommand() error {
	rows, err := h.db.Query(`
		SELECT DISTINCT directory FROM history ORDER BY timestamp DESC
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
	sb.WriteString("Index Directory\n")

	for i, dir := range directories {
		sb.WriteString(fmt.Sprintf("%d '%s'\n", i, dir))
	}

	s, err := buildFormattedString(sb.String())
	if err != nil {
		return err
	}

	cmd := exec.Command(
		"fzf", "--wrap", "-m", "--header-lines=2",
		"--height", "100%", "--border", "--ansi",
		"--prompt", "🔍 ",
	)

	cmd.Stdin = strings.NewReader(s)
	cmd.Stderr = os.Stderr

	output, err := cmd.Output()
	if err != nil {
		return err
	}
	result := strings.TrimSpace(string(output))

	dirs := make([]string, 0)
	for line := range strings.SplitSeq(result, "\n") {
		// extract the path portion
		line = strings.Split(line, DELIMITER+" ")[1]
		// clean from single quotes
		line = strings.ReplaceAll(line, "'", "")

		dirs = append(dirs, line)
	}

	return h.DeleteMultipleCommands("directory", dirs)
}

func (h *DatabaseHistory) RemoveCommand(cwd string) error {
	commands, err := h.GetCommands(`
		SELECT * FROM history WHERE directory = ? ORDER BY timestamp DESC`, cwd,
	)
	if err != nil {
		return err
	}

	selectedCommands, err := selectCommands(commands, "Remove Commands")
	if err != nil {
		return err
	}

	commandsId := make([]string, 0)
	for _, command := range selectedCommands {
		commandsId = append(commandsId, command.ID)
	}

	return h.DeleteMultipleCommands("id", commandsId)
}

func (h *DatabaseHistory) SelectFromHistory() (TaskCommand, error) {
	commands, err := h.GetCommands("SELECT * FROM history ORDER BY timestamp DESC")
	if err != nil {
		return TaskCommand{}, err
	}
	return selectCommand(commands, "History")
}

func (h *DatabaseHistory) SelectFromDirectory(cwd string) (TaskCommand, error) {
	commands, err := h.GetCommands(`
		SELECT * FROM history WHERE directory = ? ORDER BY timestamp DESC
	`, cwd)
	if err != nil {
		return TaskCommand{}, err
	}
	return selectCommand(commands, "Current Directory")

}

func (h *DatabaseHistory) EditCommand() (TaskCommand, error) {
	command, err := h.SelectFromHistory()
	if err != nil {
		return TaskCommand{}, err
	}

	newCommand, err := command.Edit()
	if err != nil {
		return TaskCommand{}, err
	}
	newCommand.ID = GenerateID(newCommand)

	h.DeleteCommand(command)
	h.UpsertCommand(newCommand)

	return command, err

}

func (h *DatabaseHistory) UpdateCommandTimestamp(command TaskCommand) error {
	_, err := h.db.Exec(`
		UPDATE history SET timestamp = datetime('now') where id = ?
	`, command.ID)
	if err != nil {
		return err
	}
	return nil
}

// UpsertCommand inserts a new command into the database or replaces an existing one
// with the same ID.
func (h *DatabaseHistory) UpsertCommand(command TaskCommand) (TaskCommand, error) {
	_, err := h.db.Exec(`
	INSERT OR REPLACE INTO history 
		(id, label, cmd, directory, use_interactive_shell, status, exit_code, env) 
	VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`,
		command.ID,
		command.Label,
		command.Cmd,
		command.Directory,
		command.UseInteractiveShell,
		command.Status,
		command.ExitCode,
		command.Env,
	)

	if err != nil {
		return TaskCommand{}, err
	}

	return command, nil
}

// OpenDB initializes a SQLite database for command history.
//
// Parameters:
//   - dbPath: Path to the SQLite database.
//
// Returns:
//   - *HistoryManager on success.
//   - error on failure.
func OpenDB(dbPath string) (*DatabaseHistory, error) {

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS history (
			id TEXT PRIMARY KEY,
			label TEXT,
			cmd TEXT NOT NULL,
			directory TEXT NOT NULL,
			use_interactive_shell INTEGER,
			status TEXT,
			exit_code INTEGER,
			timestamp TEXT DEFAULT (strftime('%Y-%m-%d %H:%M:%f', 'now')) NOT NULL,
			env TEXT
		);
		CREATE INDEX IF NOT EXISTS idx_commands_timestamp ON history(timestamp);
		CREATE INDEX IF NOT EXISTS idx_commands_directory ON history(directory);
		CREATE INDEX IF NOT EXISTS idx_commands_label ON history(label) WHERE label IS NOT NULL AND label != '';
	`)
	if err != nil {
		return nil, err
	}

	return &DatabaseHistory{db: db}, nil
}
