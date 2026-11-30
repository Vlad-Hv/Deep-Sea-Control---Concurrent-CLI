package process

import (
	"control/internal/service/tasks"
	"control/internal/service/tasks/types"
	"control/internal/storage"
	"sync"
)

func Process(tasks <-chan tasks.Task) {
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Go(func() {
			for task := range tasks {
				markAsRunning(&task)
				result, err := task.Handle()
				if err != nil {
					//доделать обработку задачи и сохранаиение результата + создать метод сервиса по сохранению результата в его зависимость (резалт сторедж)
				}
			}
		})
	}
}

func Sender(tasks chan<- tasks.Task, taskStorage storage.TaskStorage) {
	for _, task := range taskStorage {
		tasks <- task
	}

	close(tasks)
}

func markAsRunning(task *tasks.Task) {
	analyseTask, ok := (*task).(*types.AnaliseMessages)
	if ok {
		analyseTask.Status = "running"
	} else {
		sumTask := (*task).(*types.AnaliseMessages)
		sumTask.Status = "running"
	}
}
