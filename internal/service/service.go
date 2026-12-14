package service

import (
	"control/internal/service/tasks"
	"control/internal/service/tasks/types"
	"control/internal/storage"
	"math/rand"
	"sync"
)

type Service struct {
	TaskStorage   storage.TaskStorage
	ResultStorage storage.ResultStorage
}

func NewService(ts storage.TaskStorage, rs storage.ResultStorage) *Service {
	return &Service{
		TaskStorage:   ts,
		ResultStorage: rs,
	}
}

func (s *Service) AddTask(task tasks.Task, ID int) error {
	err := s.TaskStorage.SaveTask(ID, &task)
	if err != nil {
		return err
	}

	return nil
}

func (s *Service) Tasks() *storage.TaskStorage {
	return &s.TaskStorage
}

func (s *Service) GetMutex() *sync.RWMutex {
	return &s.TaskStorage.Mu
}

func (s *Service) SaveResult(r types.Result) error {
	err := s.ResultStorage.SaveResult(r)
	if err != nil {
		return err
	}

	return nil
}

func (s *Service) TasksStatus() (map[int]string, error) {
	return s.TaskStorage.TasksStatus()
}

func (s *Service) CreateID() int {
	var ID int
	for {
		ID = rand.Intn(900) + 100
		if err := s.validateID(ID); err != nil {
			continue
		} else {
			break
		}
	}

	return ID
}
