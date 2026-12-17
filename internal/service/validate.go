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

func (s *Service) validateIDExist(ID int) error {
	for _, tasks := range s.TaskStorage.Tasks {
		for taskID := range tasks {
			if taskID == ID {
				return errors.New("ID already exist")
			}
		}
	}

	return nil
}
