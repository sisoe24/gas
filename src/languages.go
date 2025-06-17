package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
)

type languageProfile struct {
	Exec    []string `json:"exec"`
	Snippet []string `json:"snippet"`
}

type languageProfiles map[string]languageProfile

func listLanguages(config Config) {
	fmt.Printf("Ext.   | Command\n")
	fmt.Printf("──────────────────────────────\n")
	for k, v := range config.LanguageProfilesMap {
		padding := strings.Repeat(" ", 5-len(k))
		fmt.Printf("- %s%s: %s\n", k, padding, strings.Join(v.Exec, " "))
	}
	fmt.Printf("──────────────────────────────\n")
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
