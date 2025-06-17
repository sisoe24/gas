package main

import (
	"bytes"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const TEMP_FILE_NAME = "grun_tmp"

func CreateTempFile(
	language languageProfile,
	tmpdir, ext, tempName, label string,
) (filePath string, error error) {

	var fileName string
	if tempName != "" {
		fileName = fmt.Sprintf("%s.%s", tempName, ext)
	} else {
		time := time.Now().Format("20060102_150405")
		if label == "" {
			fileName = fmt.Sprintf("%s-%s.%s", TEMP_FILE_NAME, time, ext)
		} else {
			fileName = fmt.Sprintf("%s-%s-%s.%s", TEMP_FILE_NAME, label, time, ext)
		}
	}

	tempFilePath := filepath.Join(tmpdir, fileName)
	data := []byte(strings.Join(language.Snippet, "\n"))

	err := os.WriteFile(tempFilePath, data, 0644)
	if err != nil {
		return "", err
	}

	return tempFilePath, nil
}

func GetTempFiles(tmpdir string) []string {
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

func DeleteTempFiles(files []string) {
	for _, file := range files {
		if err := os.Remove(file); err != nil {
			fmt.Fprintf(os.Stderr, "error deleting file %v\n", err)
			continue
		}
	}
	fmt.Println("Done")
}

func SelectTempFile(files []string) (string, error) {
	if len(files) == 0 {
		return "", errors.New("no recent files")
	}
	var b strings.Builder
	for _, file := range files {
		b.WriteString(fmt.Sprintf("%s\x00%s\n", filepath.Base(file), file))
	}

	cmd := exec.Command(
		"fzf", "--wrap",
		"--delimiter", "\\x00", "--with-nth", "1",
		"--preview", getScriptPreviewCommand(2),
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
