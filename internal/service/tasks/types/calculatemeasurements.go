package types

import "time"

type Sum struct {
	ID           int
	Measurements []int
	HandleTime   time.Duration
	WaitTime     time.Duration
	Status       string
}

func (s Sum) Handle() (int, error) {
	var sum int
	for _, measurement := range s.Measurements {
		sum += measurement
	}
	return sum, nil
}

func ModifySumTask(numbers []int, handleTime int, limitTime int) Sum {
	return Sum{
		Measurements: numbers,
		Status:       "created",
		HandleTime:   time.Duration(handleTime) * time.Millisecond,
		WaitTime:     time.Duration(limitTime) * time.Millisecond,
	}
}
