package main

import (
	"strings"
)

func removeProfanity(message *string) {
	// ?
	toReplace := []string{"fubb", "shiz", "witch"}
	for _, word := range toReplace {
		replacement := strings.Repeat("*", len(word))
		*message = strings.ReplaceAll(*message, word, replacement)
	}
}
