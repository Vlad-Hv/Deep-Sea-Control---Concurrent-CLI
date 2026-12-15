package types

import (
	"context"
	"sync"
	"time"
)

type Sum struct {
	ID           int
	Measurements []int
	Mu           *sync.RWMutex
	Time
	Cancelation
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
			s.Mu.RLock()
			if s.Status == "canceled" {
				s.Mu.RUnlock()
				return 0, nil
			}
			s.Mu.RUnlock()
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

	case <-s.Ctx.Done():
		return 0, nil
	}

}

func (s *Sum) ReturnStatus() string {
	/*	s.Mu.RLock()
		defer s.Mu.RUnlock()*/
	return s.Status
}

func (s Sum) ReturnLimitTime() time.Duration {
	return s.WaitTime
}

func (s *Sum) MarkAs(status string) {
	s.Mu.Lock()
	defer s.Mu.Unlock()
	s.Status = status
}

func (s *Sum) Cancel() {
	s.CancelFunc()
}

func ModifySumTask(numbers []int, handleTime int, limitTime int, ID int, mu *sync.RWMutex) Sum {
	ctx, cancel := context.WithCancel(context.Background())
	return Sum{
		Measurements: numbers,
		Status:       "created",
		Mu:           mu,
		ID:           ID,
		HandleTime:   time.Duration(handleTime) * time.Millisecond,
		WaitTime:     time.Duration(limitTime) * time.Millisecond,
		Ctx:          ctx,
		CancelFunc:   cancel,
	}
}
