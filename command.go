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
	// Create a clean structure with config section for editable fields
	editData := map[string]any{
		"config": map[string]any{
			"label":             c.Label,
			"command":           c.Cmd,
			"env":               c.Env,
			"interactive_shell": c.UseInteractiveShell,
		},
		"_info_": map[string]any{
			"_instructions": "Edit the 'config' fields and save to update your command.",
			"directory":     c.Directory,
			"examples": map[string]any{
				"label":   "deploy-staging",
				"command": "make build && ./deploy.sh",
				"env":     "ENV=staging DEBUG=true",
			},
		},
	}

	f, err := os.CreateTemp("", "edit_command_*.json")
	if err != nil {
		return CommandDB{}, err
	}

	defer os.Remove(f.Name())
	defer f.Close()

	filename := f.Name()
	writeJSONFile(filename, editData)

	// edit the command in the editor
	openEditor(filename)

	var result map[string]any
	err = readJSONFile(filename, &result)
	if err != nil {
		return CommandDB{}, fmt.Errorf("failed to parse edited JSON: %w", err)
	}

	// Extract values with type checking
	newCmd := CommandDB{
		ID:        c.ID,
		Directory: c.Directory, // Keep original directory
		Status:    c.Status,
		ExitCode:  c.ExitCode,
		Timestamp: c.Timestamp,
	}

	// Extract the config section
	config, ok := result["config"].(map[string]any)
	if !ok {
		return CommandDB{}, fmt.Errorf("missing or invalid 'config' section in edited JSON")
	}

	// Extract values from config section
	if val, ok := config["label"].(string); ok {
		newCmd.Label = val
	}
	if val, ok := config["command"].(string); ok {
		newCmd.Cmd = val
	}
	if val, ok := config["env"].(string); ok {
		newCmd.Env = val
	}
	if val, ok := config["interactive_shell"].(bool); ok {
		newCmd.UseInteractiveShell = val
	}

	return newCmd, nil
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
