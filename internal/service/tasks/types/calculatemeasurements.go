package types

import "time"

type Sum struct {
	Measurements []int
	HandleTime   time.Duration
	WaitTime     time.Duration
}

func (s Sum) Handle() int {
	var sum int
	for _, measurement := range s.Measurements {
		sum += measurement
	}
	return sum
}

func ModifySumTask(numbers []int, handleTime int, limitTime int) Sum {
	return Sum{
		Measurements: numbers,
		HandleTime:   time.Duration(handleTime) * time.Millisecond,
		WaitTime:     time.Duration(limitTime) * time.Millisecond,
	}
}
