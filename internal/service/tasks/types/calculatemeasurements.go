package types

import (
	"context"
	"time"
)

type Sum struct {
	ID           int
	Measurements []int
	Time
}

/*
var (

	errTimeout = errors.New("timeout")

)
*/
func (s *Sum) Handle(ctx context.Context) (int, error) {
	var sum int
	select {
	case <-time.After(s.HandleTime):
		for _, measurement := range s.Measurements {
			select {
			case <-ctx.Done():
				return 0, nil

			default:
				sum += measurement
			}
		}
		return sum, nil

	case <-ctx.Done():
		return 0, nil
	}

}

func (s *Sum) ReturnStatus() string {
	return s.Status
}

func (s Sum) ReturnLimitTime() time.Duration {
	return s.WaitTime
}

func (s *Sum) MarkAs(status string) {
	s.Status = status
}

func ModifySumTask(numbers []int, handleTime int, limitTime int, ID int) Sum {
	return Sum{
		Measurements: numbers,
		Status:       "created",
		ID:           ID,
		HandleTime:   time.Duration(handleTime) * time.Millisecond,
		WaitTime:     time.Duration(limitTime) * time.Millisecond,
	}
}
