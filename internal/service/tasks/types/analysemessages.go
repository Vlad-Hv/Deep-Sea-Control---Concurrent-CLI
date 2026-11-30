package types

import (
	"strings"
	"time"
)

type AnaliseMessages struct {
	Message    string
	HandleTime time.Duration
	WaitTime   time.Duration
}

func (a AnaliseMessages) Handle() int {
	words := strings.Fields(a.Message)
	wordSum := len(words)
	return wordSum
}

func ModifyMessagesTask(message string, handleTime, limitTime int) AnaliseMessages {
	return AnaliseMessages{
		Message:    message,
		HandleTime: time.Duration(handleTime) * time.Millisecond,
		WaitTime:   time.Duration(limitTime) * time.Millisecond,
	}
}
