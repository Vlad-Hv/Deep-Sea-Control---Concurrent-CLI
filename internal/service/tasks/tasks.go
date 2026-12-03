package tasks

import "time"

type Task interface {
	Handle() (int, error)
	MarkAs(string)
	ReturnStatus() string
	ReturnLimitTIme() time.Duration
}
