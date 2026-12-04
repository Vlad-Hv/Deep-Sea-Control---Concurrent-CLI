package process

import (
	"context"
	"control/internal/service"
	"control/internal/service/tasks"
	"control/internal/service/tasks/types"
	"control/internal/storage"
	"sync"
	"time"
)

func Process(s *service.Service, taskList <-chan *tasks.Task, IDch <-chan int, ctx context.Context) {
	var result types.Result
	var task *tasks.Task
	var ID int
	var wg sync.WaitGroup
	var mu sync.Mutex
	for i := 0; i < 2; i++ {
		wg.Go(func() {
			for {
				select {
				case <-ctx.Done():
					return

				case task = <-taskList:
				}
				select {
				case <-ctx.Done():
					return

				case ID = <-IDch:
				}
				taskCtx, cancel := context.WithTimeout(ctx, (*task).ReturnLimitTime()*time.Millisecond)
				defer cancel()
				select {
				case <-taskCtx.Done():
					result.ID = ID
					if deadline, ok := ctx.Deadline(); ok {
						if time.Until(deadline) <= 0 {
							result.Status = "full context timeout"
						}
					}
					result.Status = "timeout"

				default:
					result = processing(task, ID, taskCtx)
				}
				mu.Lock()
				s.SaveResult(result)
				mu.Unlock()
			}
		})
	}

	wg.Wait()
}

func Sender(tasks chan<- *tasks.Task, taskStorage *storage.TaskStorage, IDch chan<- int, ctx context.Context) {
	defer close(tasks)
	for ID, task := range taskStorage.Tasks {
		if err := validateTask(*task); err != nil {
			continue
		}

		if err := validateTaskCanceled(*task); err != nil {
			continue
		}

		select {
		case <-ctx.Done():
			return

		case tasks <- task:
			select {
			case <-ctx.Done():
				return

			case IDch <- ID:
			}
		}
	}

}

func processing(task *tasks.Task, ID int, ctx context.Context) types.Result {
	var result types.Result
	result.ID = ID
	if err := validateTaskCanceled(*task); err != nil {
		result.Status = "task canceled"
		return result
	}
	(*task).MarkAs("running")

	if err := validateTaskCanceled(*task); err != nil {
		result.Status = "task canceled"
		return result
	}
	amount, err := (*task).Handle(ctx)
	result.Result = amount
	if err != nil {
		result.Status = "timeout"
		(*task).MarkAs("timeout")
		return result

	}
	result.Status = "done"
	(*task).MarkAs("done")

	return result
}
