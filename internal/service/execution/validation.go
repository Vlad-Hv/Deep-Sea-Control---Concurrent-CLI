package execution

import (
	"control/internal/service/tasks"
	"control/internal/storage"
	"errors"
)

var (
	errIncorrectOption = errors.New("incorrect option")
	errNoTask          = errors.New("task list is empty")
	errDoubleWork      = errors.New("station already working")
	errTaskDone        = errors.New("task already done")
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

func validateCancel(task *tasks.Task) error {
	if (*task).ReturnStatus() == "done" {
		return errTaskDone
	}

	if (*task).ReturnStatus() == "timeout" {
		return errTaskDone
	}

	return nil
}
