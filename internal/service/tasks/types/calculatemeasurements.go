package types

import "time"

type Sum struct {
	ID           int
	Measurements []int
	Time
}

func (s *Sum) Handle() (int, error) {
	var sum int
	for _, measurement := range s.Measurements {
		sum += measurement
	}
	return sum, nil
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

func ModifySumTask(numbers []int, handleTime int, limitTime int) Sum {
	return Sum{
		Measurements: numbers,
		Status:       "created",
		HandleTime:   time.Duration(handleTime) * time.Millisecond,
		WaitTime:     time.Duration(limitTime) * time.Millisecond,
	}
}
