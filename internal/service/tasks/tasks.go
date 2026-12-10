package tasks

import (
	"context"
	"sync"
	"time"
)

type Task interface {
	Handle(context.Context) (int, error)
	MarkAs(string, *sync.RWMutex)
	ReturnStatus() string
	ReturnLimitTime() time.Duration
}
