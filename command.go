package main

import (
	"crypto/md5"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"os"
	"strings"
)

type CommandDB struct {
	ID                  string
	Label               string
	Cmd                 string
	Directory           string
	UseInteractiveShell bool
	Status              string
	ExitCode            int
	Timestamp           string
	Env                 string
}

func (c CommandDB) String() string {
	s := fmt.Sprintf("ID                 : %s\n", c.ID)
	s += fmt.Sprintf("Last Used          : %s\n", c.Timestamp)
	s += fmt.Sprintf("Label              : %s\n", c.Label)
	s += fmt.Sprintf("Exec               : %s\n", c.Cmd)
	s += fmt.Sprintf("Env                : %s\n", c.Env)
	s += fmt.Sprintf("Directory          : %s\n", c.Directory)
	s += fmt.Sprintf("Status             : %s\n", c.Status)
	s += fmt.Sprintf("ExitCode           : %d\n", c.ExitCode)
	s += fmt.Sprintf("Load Shell Profile : %v\n", c.UseInteractiveShell)
	return s
}

func (c CommandDB) EncodedString() string {
	return base64.StdEncoding.EncodeToString([]byte(c.String()))
}

func (c CommandDB) GetEnv() []string {
	var env = make([]string, 0)

	for value := range strings.SplitSeq(c.Env, " ") {
		value = strings.TrimSpace(value)
		env = append(env, value)
	}

	return env
}

func (c CommandDB) EditCommand() (CommandDB, error) {

	editableFields := map[string]map[string]any{
		"Label": {
			"value":       c.Label,
			"description": "The label for the command",
			"example":     "Build Project",
		},
		"Command": {
			"value":       c.Cmd,
			"description": "The actual command to execute",
			"example":     "go build ./...",
		},
		"Use Interactive Shell": {
			"value":       c.UseInteractiveShell,
			"description": "Whether to use an interactive shell (true/false)",
		},
		"Env": {
			"value":       c.Env,
			"description": "Environment variables for the command",
			"example":     "GOOS=linux DEV=1",
		},
		"Directory": {
			"value":       c.Directory,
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
		ID:                  c.ID,
		Label:               cmd["Label"]["value"].(string),
		Cmd:                 cmd["Command"]["value"].(string),
		Directory:           cmd["Directory"]["value"].(string),
		UseInteractiveShell: cmd["Use Interactive Shell"]["value"].(bool),
		Env:                 cmd["Env"]["value"].(string),
		Status:              c.Status,
		ExitCode:            c.ExitCode,
		Timestamp:           c.Timestamp,
	}, nil
}

func GenerateID(c CommandDB) string {
	hash := md5.Sum(fmt.Appendf(nil, "%s%s%s", c.Directory, c.Cmd, c.Env))
	return hex.EncodeToString(hash[:])
}

func NewCommand(dir, cmdStr, label, env string, interactive bool) CommandDB {

	cmdStr = strings.TrimSpace(cmdStr)
	cmd := CommandDB{
		Label:               label,
		Cmd:                 cmdStr,
		UseInteractiveShell: interactive,
		Directory:           dir,
		Env:                 env,
	}
	cmd.ID = GenerateID(cmd)

	return cmd

}
