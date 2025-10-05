package repl

import "strings"

func CleanInput(text string) []string {
	text = strings.TrimSpace(text)
	text = strings.ToLower(text)
	slices := strings.Fields(text)
	return slices
}
