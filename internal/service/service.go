package service

import (
	"control/internal/service/tasks"
	"control/internal/storage"
	"math/rand"
)

type Service struct {
	TaskStorage storage.TaskStorage
}

func NewService(s storage.TaskStorage) *Service {
	return &Service{
		TaskStorage: s,
	}
}

func (s Service) AddTask(task tasks.Task) error {
	var ID int

	for {
		ID = rand.Intn(900) + 100
		if err := s.validateID(ID); err != nil {
			continue
		} else {
			break
		}
	}

	err := s.TaskStorage.SaveTask(ID, &task)
	if err != nil {
		return err
	}

	return nil
}

func (s Service) Tasks() storage.TaskStorage {
	return s.TaskStorage
}
