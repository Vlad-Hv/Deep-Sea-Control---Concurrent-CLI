package storage

import "control/internal/service/tasks/types"

type ResultStorage []types.Result

func CreateResultStorage() ResultStorage {
	return ResultStorage{}
}

func (s *ResultStorage) SaveResult(result types.Result) error {
	*s = append(*s, result)
	return nil
}
