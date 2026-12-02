package process

import (
	"control/internal/service/tasks"
	"errors"
)

var (
	errTaskInProccess = errors.New("task already in process or done")
)

func validateTask(task tasks.Task) error {
	status := task.ReturnStatus()

	if status != "created" {
		return errTaskInProccess
	}
	return nil
}
