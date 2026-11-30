package storage

import "control/internal/service/tasks"

type TaskStorage map[int]*tasks.Task

func CreateTaskStorage() TaskStorage {
	taskStorage := make(TaskStorage)
	return taskStorage
}

func (s TaskStorage) SaveTask(ID int, task *tasks.Task) error {
	s[ID] = task
	return nil
}
