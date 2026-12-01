package process

import (
	"control/internal/service"
	"control/internal/service/tasks"
	"control/internal/service/tasks/types"
	"control/internal/storage"
	"sync"
)

func Process(s *service.Service, tasks <-chan *tasks.Task, IDch <-chan int) {
	var wg sync.WaitGroup
	var mu sync.Mutex
	for i := 0; i < 2; i++ {
		wg.Go(func() {
			for task := range tasks {
				ID := <-IDch
				result := processing(task, ID)
				mu.Lock()
				s.SaveResult(result)
				mu.Unlock()
			}
		})
	}

	wg.Wait()
}

func Sender(tasks chan<- *tasks.Task, taskStorage storage.TaskStorage, IDch chan<- int) {
	for ID, task := range taskStorage {
		if err := validateTask(*task); err != nil {
			continue
		}
		tasks <- task
		IDch <- ID
	}

	close(tasks)
}

func processing(task *tasks.Task, ID int) types.Result {
	var result types.Result
	markAs(task, "running")
	result.ID = ID
	amount, err := (*task).Handle()
	if err != nil {
		result.Result = amount
		result.Status = "done with error"
		markAs(task, "error")
		return result
		//доделать обработку задачи и сохранаиение результата + создать метод сервиса по сохранению результата в его зависимость (резалт сторедж)
	}
	result.Result = amount
	result.Status = "done"
	markAs(task, "done")

	return result
}

func markAs(task *tasks.Task, resultStatus string) {
	analyseTask, ok := (*task).(*types.AnaliseMessages)

	if ok {
		analyseTask.Status = resultStatus
	} else {
		sumTask := (*task).(*types.Sum)
		sumTask.Status = resultStatus
	}
}
