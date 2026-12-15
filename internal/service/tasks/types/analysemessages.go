package types

import (
	"context"
	"strings"
	"sync"
	"time"
)

type AnaliseMessages struct {
	ID      int
	Message string
	Mu      *sync.RWMutex
	Time
	Cancelation
}

func (a *AnaliseMessages) Handle(ctx context.Context) (int, error) {
	select {
	case <-time.After(a.HandleTime):
		a.Mu.RLock()
		if a.Status == "canceled" {
			a.Mu.RUnlock()
			return 0, nil
		}
		a.Mu.RUnlock()
		words := strings.Fields(a.Message)
		wordSum := len(words)
		return wordSum, nil

	case <-ctx.Done():
		return 0, nil

	case <-a.Ctx.Done():
		return 0, nil
	}
}

func (a AnaliseMessages) ReturnStatus() string {
	/*	a.Mu.RLock()
		defer a.Mu.RUnlock()*/
	return a.Status

}

func (a AnaliseMessages) ReturnLimitTime() time.Duration {
	return a.WaitTime
}

func (a *AnaliseMessages) MarkAs(status string) {
	a.Mu.Lock()
	defer a.Mu.Unlock()
	a.Status = status
}

func (a *AnaliseMessages) Cancel() {
	a.CancelFunc()
}

func ModifyMessagesTask(message string, handleTime, limitTime, ID int, mu *sync.RWMutex) AnaliseMessages {
	ctx, cancel := context.WithCancel(context.Background())
	return AnaliseMessages{
		Message:    message,
		Status:     "created",
		Mu:         mu,
		ID:         ID,
		HandleTime: time.Duration(handleTime) * time.Millisecond,
		WaitTime:   time.Duration(limitTime) * time.Millisecond,
		Ctx:        ctx,
		CancelFunc: cancel,
	}
}
