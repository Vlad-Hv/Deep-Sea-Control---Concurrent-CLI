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

func Sender(tasks chan<- *tasks.Task, taskStorage *storage.TaskStorage, IDch chan<- int) {
	defer close(tasks)
	for ID, task := range taskStorage.Tasks {
		if err := validateTask(*task); err != nil {
			continue
		}
		tasks <- task
		IDch <- ID
	}

}

func processing(task *tasks.Task, ID int) types.Result {
	var result types.Result
	(*task).MarkAs("running")
	result.ID = ID
	amount, err := (*task).Handle()
	result.Result = amount
	if err != nil {
		result.Status = "done with error"
		(*task).MarkAs("error")
		return result

	}
	result.Status = "done"
	(*task).MarkAs("done")

	return result
}
