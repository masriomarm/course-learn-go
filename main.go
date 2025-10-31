package main

type messageToSend struct {
	message   string
	sender    user
	recipient user
}

type user struct {
	name   string
	number int
}

func isValidUser(user_s user) bool {
	if user_s.name != "" && user_s.number != 0 {
		return true
	} else {
		return false
	}
}

func canSendMessage(mToSend messageToSend) bool {
	// ?
	if isValidUser(mToSend.sender) && isValidUser(mToSend.recipient) {
		return true
	} else {
		return false
	}
}
