package main

import "strings"

type sms struct {
	id      string
	content string
	tags    []string
}

func tagMessages(messages []sms, tagger func(sms) []string) []sms {
	// ?
	for indx, msg := range messages {
		msg.tags = tagger(msg)
		if msg.tags != nil {
			messages[indx].tags = msg.tags
		}
	}
	return messages
}

type tagMap struct {
	key   string
	value string
}

func tagger(msg sms) []string {
	tags := []string{}
	content := strings.ToLower(msg.content)

	targets := []tagMap{{"urgent", "Urgent"}, {"sale", "Promo"}}

	for _, target := range targets {
		if strings.Contains(content, target.key) {
			tags = append(tags, target.value)
		}
	}
	// ?
	return tags
}
