package service

import (
	"errors"
)

func (s *Service) validateID(ID int) error {
	if _, ok := s.TaskStorage.Tasks[ID]; ok {
		return errors.New("id is already in use")
	}
	return nil
}
