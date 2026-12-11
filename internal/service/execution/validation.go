package execution

import (
	"control/internal/storage"
	"errors"
)

var (
	errIncorrectOption = errors.New("incorrect option")
	errNoTask          = errors.New("task list is empty")
	errDoubleWork      = errors.New("station already working")
)

func validateWork(taskList *storage.TaskStorage) error {
	var checker int
	/*taskList.Mu.RLock()
	defer taskList.Mu.RUnlock()*/
	if len(taskList.Tasks) == 0 {
		return errNoTask
	}
	for _, tasks := range taskList.Tasks {
		for _, task := range tasks {
			if ((*task).ReturnStatus()) == "created" {
				checker++
			}
		}
	}

	if checker == 0 {
		return errNoTask
	}
	return nil
}

func validateIsWorking(isWorking bool) error {
	if isWorking {
		return errDoubleWork
	}

	return nil
}
