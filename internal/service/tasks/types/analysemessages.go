package types

import (
	"strings"
	"time"
)

type AnaliseMessages struct {
	ID         int
	Message    string
	HandleTime time.Duration
	WaitTime   time.Duration
	Status     string
}

func (a AnaliseMessages) Handle() (int, error) {
	words := strings.Fields(a.Message)
	wordSum := len(words)
	return wordSum, nil
}

func ModifyMessagesTask(message string, handleTime, limitTime int) AnaliseMessages {
	return AnaliseMessages{
		Message:    message,
		Status:     "created",
		HandleTime: time.Duration(handleTime) * time.Millisecond,
		WaitTime:   time.Duration(limitTime) * time.Millisecond,
	}
}
