package main

type Analytics struct {
	MessagesTotal     int
	MessagesFailed    int
	MessagesSucceeded int
}

type Message struct {
	Recipient string
	Success   bool
}

// don't touch above this line

func analyzeMessage(ptrAnalytics *Analytics, msg Message) {
	if msg.Success {
		ptrAnalytics.MessagesSucceeded++
	} else {
		ptrAnalytics.MessagesFailed++
	}
	ptrAnalytics.MessagesTotal++
}

// ?
