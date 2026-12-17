package storage

import (
	"control/internal/service/tasks/types"
	"sync"
)

type ResultStorage struct {
	Results []types.Result
	Mu      sync.RWMutex
}

func CreateResultStorage() ResultStorage {
	return ResultStorage{}
}

func (s *ResultStorage) SaveResult(result types.Result) error {
	s.Mu.Lock()
	defer s.Mu.Unlock()
	s.Results = append(s.Results, result)
	return nil
}

func (s *ResultStorage) ResultReport(done, timeout *[]types.Result) {
	s.Mu.RLock()
	defer s.Mu.RUnlock()
	for _, result := range s.Results {
		switch result.Status {
		case "done":
			*done = append(*done, result)

		case "timeout":
			*timeout = append(*timeout, result)
		}
	}
}
