package storage

import (
	"control/internal/service/tasks"
	"sync"
)

type TaskStorage struct {
	Tasks []map[int]*tasks.Task
	Mu    sync.RWMutex
}

func CreateTaskStorage() TaskStorage {
	var tasks []map[int]*tasks.Task
	return TaskStorage{
		Tasks: tasks,
	}
}

func (s *TaskStorage) SaveTask(ID int, task *tasks.Task) error {
	s.Mu.Lock()
	defer s.Mu.Unlock()
	s.Tasks = append(s.Tasks, map[int]*tasks.Task{ID: task})
	return nil
}

func (s *TaskStorage) TasksStatus() (map[int]string, error) {
	conditions := make(map[int]string)
	s.Mu.RLock()
	defer s.Mu.RUnlock()
	for _, tasks := range s.Tasks {
		for ID, task := range tasks {
			conditions[ID] = (*task).ReturnStatus()
		}
	}

	return conditions, nil
}

func (s *TaskStorage) MissionReport(otherTasks map[int]tasks.Task) {
	for _, tasks := range s.Tasks {
		for ID, task := range tasks {
			if (*task).ReturnStatus() == "created" || (*task).ReturnStatus() == "canceled" {
				otherTasks[ID] = *task
			}
		}
	}
}
