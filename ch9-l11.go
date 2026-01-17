package main

import "strings"

func countDistinctWords(messages []string) int {
	// ?
	wordsDistinct := make(map[string]struct{})
	for _, msg := range messages {
		wordsMsg := strings.Fields(msg)
		for _, word := range wordsMsg {
			key := strings.ToLower(word)
			wordsDistinct[key] = struct{}{}
		}
	}
	return len(wordsDistinct)
}
