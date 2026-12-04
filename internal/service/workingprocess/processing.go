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

func Process(s *service.Service, taskList <-chan *tasks.Task, IDch <-chan int, done <-chan struct{}, ctx context.Context) string {
	var finishStatus string
	var wg sync.WaitGroup
	var mu sync.Mutex
	for i := 0; i < 2; i++ {
		wg.Go(func() {
			for {
				var result types.Result
				select {
				case <-ctx.Done():
					mu.Lock()
					finishStatus = "timeout"
					mu.Unlock()
					return

				case task, ok := <-taskList:
					if !ok {
						mu.Lock()
						select {
						case <-done:
							return

						default:
							finishStatus = "timeout"
						}
						mu.Unlock()
						return
					}
					select {
					case <-ctx.Done():
						mu.Lock()
						finishStatus = "timeout"
						mu.Unlock()
						return

					case ID := <-IDch:
						taskCtx, cancel := context.WithTimeout(ctx, (*task).ReturnLimitTime()*time.Millisecond)
						defer cancel()
						select {
						case <-taskCtx.Done():
							result.ID = ID
							if deadline, ok := ctx.Deadline(); ok {
								if time.Until(deadline) <= 0 {
									mu.Lock()
									finishStatus = "full context timeout"
									mu.Unlock()
									return
								}
							}
							result.Status = "timeout"

						default:
							result = processing(task, ID, taskCtx)
							cancel()
						}
						mu.Lock()
						s.SaveResult(result)
						mu.Unlock()
					}
				}

			}
		})
	}

	wg.Wait()

	return finishStatus //возможно, если одна горутина таймаут, а вторая закочила, то неопределенное поведение
}

func Sender(tasks chan<- *tasks.Task, taskStorage *storage.TaskStorage, IDch chan<- int, done chan<- struct{}, ctx context.Context) {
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

	close(done)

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
