package types

import (
	"context"
	"strings"
	"time"
)

type AnaliseMessages struct {
	ID      int
	Message string
	Time
}

func (a *AnaliseMessages) Handle(ctx context.Context) (int, error) {
	select {
	case <-time.After(a.WaitTime * time.Millisecond):
		words := strings.Fields(a.Message)
		wordSum := len(words)
		return wordSum, nil

	case <-ctx.Done():
		return 0, errTimeout
	}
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
