package main

import "github.com/sisoe24/vsf"

const DELIMITER = "│"

func buildFormattedString(text string) (string, error) {
	s, err := vsf.FormatWithSeparator(text, " ", DELIMITER, 0, "═")
	if err != nil {
		return "", err
	}
	return s, nil
}
