package main

import "github.com/sisoe24/vsf"

func buildFormattedString(text string) (string, error) {
	s, err := vsf.FormatWithSeparator(text, " ", "│", 0, "═")
	if err != nil {
		return "", err
	}
	return s, nil
}
