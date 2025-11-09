package main

import "strings"

func cleanInput(text string) []string {
	var words []string
	lowerText := strings.ToLower(text)
	words = strings.Fields(lowerText)
	return words
}