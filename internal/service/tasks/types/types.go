package types

import (
	"context"
	"time"
)

type Time struct {
	HandleTime time.Duration
	WaitTime   time.Duration
	Status     string
}

type Cancelation struct {
	Ctx        context.Context
	CancelFunc context.CancelFunc
}
