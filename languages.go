package main

import (
	"fmt"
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
