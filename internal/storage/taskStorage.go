package storage

import (
	"control/internal/service/tasks"
	"sync"
)

type TaskStorage struct {
	Tasks map[int]*tasks.Task
	Mu    sync.RWMutex
}

func CreateTaskStorage() TaskStorage {

	return TaskStorage{
		Tasks: make(map[int]*tasks.Task),
	}
}

func (s *TaskStorage) SaveTask(ID int, task *tasks.Task) error {
	s.Mu.Lock()
	defer s.Mu.Unlock()
	s.Tasks[ID] = task
	return nil
}

func (s *TaskStorage) TasksStatus() (map[int]string, error) {
	conditions := make(map[int]string)
	s.Mu.RLock()
	defer s.Mu.RUnlock()
	for ID, task := range s.Tasks {
		conditions[ID] = (*task).ReturnStatus()
	}

	return conditions, nil
}
