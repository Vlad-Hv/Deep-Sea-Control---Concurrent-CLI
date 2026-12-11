package service

import (
	"errors"
)

func (s *Service) validateID(ID int) error {
	for _, tasks := range s.TaskStorage.Tasks {
		if _, ok := tasks[ID]; ok {
			return errors.New("id is already in use")
		}
	}

	return nil
}
