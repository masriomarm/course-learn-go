package main

type notification interface {
	importance() int
}

type directMessage struct {
	senderUsername string
	messageContent string
	priorityLevel  int
	isUrgent       bool
}

type groupMessage struct {
	groupName      string
	messageContent string
	priorityLevel  int
}

type systemAlert struct {
	alertCode      string
	messageContent string
}

// ?

func (m directMessage) importance() int {
	ret := m.priorityLevel

	if m.isUrgent {
		ret = 50
	}

	return ret
}

func (m groupMessage) importance() int {
	ret := m.priorityLevel
	return ret
}

func (m systemAlert) importance() int {
	ret := 100

	return ret
}

func processNotification(n notification) (string, int) {
	// ?
	switch t := n.(type) {
	case directMessage:
		return t.senderUsername, t.importance()
	case groupMessage:
		return t.groupName, t.importance()
	case systemAlert:
		return t.alertCode, t.importance()
	default:
		return "", 0
	}
}
