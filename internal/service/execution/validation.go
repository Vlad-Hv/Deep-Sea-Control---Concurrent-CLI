package execution

import (
	"control/internal/storage"
	"errors"
)

var (
	errIncorrectOption = errors.New("incorrect option")
	errNoTask          = errors.New("task list is empty")
)

func validateWork(taskList *storage.TaskStorage) error {
	taskList.Mu.RLock()
	defer taskList.Mu.RUnlock()
	if len(taskList.Tasks) == 0 {
		return errNoTask
	}

	//make checking tasks status
	return nil
}
