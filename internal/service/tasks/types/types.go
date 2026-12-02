package types

import "time"

type Time struct {
	HandleTime time.Duration
	WaitTime   time.Duration
	Status     string
}
