package process

import (
	"control/internal/service/tasks"
	"errors"
)

var (
	errTaskInProccess = errors.New("task already in process or done")
	errTaskCanceled   = errors.New("task already canceled")
)

func validateTask(task tasks.Task) error {
	status := task.ReturnStatus()

	if status != "created" {
		return errTaskInProccess
	}
	return nil
}

func validateTaskCanceled(task tasks.Task) error {
	if task.ReturnStatus() == "canceled" {
		return errTaskCanceled
	}
	//дописать проверку статуса на отменненность, дописать прерываемость, и сделать ожидание на обработке
	return nil
}
