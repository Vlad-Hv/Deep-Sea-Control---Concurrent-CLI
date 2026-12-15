package process

import (
	"control/internal/service/tasks"
	"errors"
	"sync"
)

var (
	errTaskInProccess = errors.New("task already in process or done")
	errTaskCanceled   = errors.New("task already canceled")
)

func validateTask(task tasks.Task, mu *sync.RWMutex) error {
	mu.RLock()
	defer mu.RUnlock()
	status := task.ReturnStatus()

	if status != "created" {
		return errTaskInProccess
	}
	return nil
}

func validateTaskCanceled(task tasks.Task, mu *sync.RWMutex) error {
	mu.RLock()
	defer mu.RUnlock()
	if task.ReturnStatus() == "canceled" {
		return errTaskCanceled
	}
	//дописать проверку статуса на отменненность, дописать прерываемость, и сделать ожидание на обработке
	return nil
}
