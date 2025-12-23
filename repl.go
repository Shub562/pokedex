package main

import "strings"

func cleanInput(text string) []string {
	trimmed := strings.TrimSpace(text)
	words := strings.Fields(trimmed)
	return words
}
