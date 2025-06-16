package main

import (
	"os"
)


func editCommand(command CommandDB) (CommandDB, error) {

	editableFields := map[string]map[string]any{
		"Label": {
			"value":       command.Label,
			"description": "The label for the command",
			"example":     "Build Project",
		},
		"Command": {
			"value":       command.Cmd,
			"description": "The actual command to execute",
			"example":     "go build ./...",
		},
		"Language": {
			"value":       command.Language,
			"description": "The programming or scripting language. Leave empty for shell commands.",
			"example":     "",
		},
		"Use Interactive Shell": {
			"value":       command.UseInteractiveShell,
			"description": "Whether to use an interactive shell (true/false)",
		},
		"Env": {
			"value":       command.Env,
			"description": "Environment variables for the command",
			"example":     "GOOS=linux DEV=1",
		},
		"Directory": {
			"value":       command.Directory,
			"description": "Working directory for the command",
			"example":     "./cmd",
		},
	}

	f, err := os.CreateTemp("", "edit_command_*.json")
	if err != nil {
		return CommandDB{}, err
	}

	defer os.Remove(f.Name())
	defer f.Close()

	filename := f.Name()
	writeJSONFile(filename, editableFields)

	// edit the command in the editor
	openEditor(filename)

	var cmd map[string]map[string]any

	err = readJSONFile(filename, &cmd)
	if err != nil {
		return CommandDB{}, err
	}

	return CommandDB{
		ID:                  command.ID,
		Label:               cmd["Label"]["value"].(string),
		Cmd:                 cmd["Command"]["value"].(string),
		Directory:           cmd["Directory"]["value"].(string),
		Language:            cmd["Language"]["value"].(string),
		UseInteractiveShell: cmd["Use Interactive Shell"]["value"].(bool),
		Env:                 cmd["Env"]["value"].(string),
		Status:              command.Status,
		ExitCode:            command.ExitCode,
		Timestamp:           command.Timestamp,
	}, nil
}
