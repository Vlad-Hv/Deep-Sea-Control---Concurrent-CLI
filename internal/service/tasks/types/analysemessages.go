package types

import (
	"strings"
	"time"
)

type AnaliseMessages struct {
	ID      int
	Message string
	Time
}

func (a *AnaliseMessages) Handle() (int, error) {
	words := strings.Fields(a.Message)
	wordSum := len(words)
	return wordSum, nil
}

func (a AnaliseMessages) ReturnStatus() string {
	return a.Status
}

func (a AnaliseMessages) ReturnLimitTime() time.Duration {
	return a.WaitTime
}

func (a *AnaliseMessages) MarkAs(status string) {
	a.Status = status
}

func ModifyMessagesTask(message string, handleTime, limitTime int) AnaliseMessages {
	return AnaliseMessages{
		Message:    message,
		Status:     "created",
		HandleTime: time.Duration(handleTime) * time.Millisecond,
		WaitTime:   time.Duration(limitTime) * time.Millisecond,
	}
}
