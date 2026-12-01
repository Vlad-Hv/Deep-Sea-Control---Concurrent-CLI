package process

import (
	"control/internal/service/tasks"
	"control/internal/service/tasks/types"
	"errors"
)

var (
	errTaskInProccess = errors.New("task already in process or done")
)

func validateTask(task tasks.Task) error {
	analyseTask, ok := task.(types.AnaliseMessages)
	if ok {
		if analyseTask.Status != "created" {
			return errTaskInProccess
		}
	} else {
		sumTask := task.(types.Sum)
		if sumTask.Status != "created" {
			return errTaskInProccess
		}
	}

	return nil
}
