package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// func executeLanguageCommand(
// 	language languageProfile,
// 	command CommandDB,
// 	tempDir string,
// 	verbose bool,
// ) error {
// 	fileCmd := filepath.Join(command.Directory, command.Cmd)

// 	replacePlaceholders := map[string]string{
// 		"$file":    fileCmd,
// 		"$tempdir": tempDir,
// 	}

// 	execString := strings.Join(language.Exec, " ")
// 	for placeholder, value := range replacePlaceholders {
// 		execString = strings.ReplaceAll(execString, placeholder, value)
// 	}

// 	shellOpt := getShellConfig(execString, command.UseInteractiveShell)

// 	cmd := exec.Command(shellOpt.path, shellOpt.args...)
// 	cmd.Stdout = os.Stdout
// 	cmd.Stderr = os.Stderr
// 	if command.Env != "" {
// 		cmd.Env = os.Environ()
// 		cmd.Env = append(cmd.Env, command.GetEnv()...)
// 	}

// 	if verbose {
// 		fmt.Println(cmd)
// 	}

// 	if err := cmd.Run(); err != nil {
// 		return err
// 	}
// 	return nil
// }

func executeShellCommand(command CommandDB, verbose bool) error {
	shellOpt := getShellConfig(command.Cmd, command.UseInteractiveShell)

	os.Chdir(command.Directory)
	cmd := exec.Command(shellOpt.path, shellOpt.args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if command.Env != "" {
		cmd.Env = os.Environ()
		cmd.Env = append(cmd.Env, command.GetEnv()...)
	}
	if verbose {
		fmt.Println(cmd)
	}

	if err := cmd.Run(); err != nil {
		return err
	}

	return nil
}

func processCommand(
	db DatabaseHistory,
	command CommandDB,
	verbose bool,
) {
	// executeCommand := func() error {
	// 	if command.Language != "" {
	// 		language := config.LanguageProfilesMap[command.Language]
	// 		return executeLanguageCommand(language, command, config.TempDir, verbose)
	// 	}
	// 	return executeShellCommand(command, verbose)
	// }

	if err := executeShellCommand(command, verbose); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			command.ExitCode = exitErr.ExitCode()
			command.Status = err.Error()
		} else if strings.Contains(err.Error(), "executable file not found") {
			command.ExitCode = 127
			command.Status = "executable file not found"
		} else {
			command.ExitCode = 1 // Generic error
			command.Status = err.Error()
		}

		// delete if it's a "not found" error
		if command.ExitCode == 127 {
			db.DeleteCommand(command)
			return
		}
	} else {
		command.Status = "success"
		command.ExitCode = 0
	}

	db.UpdateCommandTimestamp(command)
	db.UpsertCommand(command)
}
