package main

import "github.com/sisoe24/vsf"

const DELIMITER_VERTICAL = "│"
const DELIMITER_HORIZONTAL = "═"

func buildFormattedString(text string) (string, error) {
	s, err := vsf.FormatWithSeparator(text, " ", DELIMITER_VERTICAL, 0, DELIMITER_HORIZONTAL)
	if err != nil {
		return "", err
	}
	return s, nil
}
