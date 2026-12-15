package tasks

import (
	"context"
	"time"
)

type Task interface {
	Handle(context.Context) (int, error)
	MarkAs(string)
	ReturnStatus() string
	ReturnLimitTime() time.Duration
	Cancel()
}
