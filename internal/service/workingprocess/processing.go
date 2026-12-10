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

func Process(s *service.Service, taskList <-chan *tasks.Task, IDch <-chan int, done <-chan struct{}, timeout <-chan struct{}, ctx context.Context, taskMu *sync.RWMutex) string {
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
					finishStatus = "full context timeout"
					mu.Unlock()
					return

				case task, ok := <-taskList:
					if !ok {
						mu.Lock()
						defer mu.Unlock()
						select {
						case <-done:
							deadline, ok := ctx.Deadline()
							if ok {
								if time.Until(deadline) <= 0 {
									finishStatus = "full context timeout"
									break
								}
							}
							finishStatus = "All done"

						case <-timeout: //попробовать заменить на если контекст доне
							finishStatus = "full context timeout"

						case <-ctx.Done():
							finishStatus = "full context timeout"
						}

						return
					}
					select {
					case <-ctx.Done():
						mu.Lock()
						finishStatus = "full context timeout"
						mu.Unlock()
						return

					case ID := <-IDch:
						taskCtx, cancel := context.WithTimeout(ctx, (*task).ReturnLimitTime())
						/*deadline, _ := ctx.Deadline()
						fmt.Println("LimitTime:", (*task).ReturnLimitTime(), "\nparent ctx:", time.Until(deadline))*/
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
							result = processing(task, ID, taskCtx, cancel, taskMu) //стопнулся здесь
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

func Sender(tasks chan<- *tasks.Task, taskStorage *storage.TaskStorage, IDch chan<- int, done chan<- struct{}, timeout chan<- struct{}, ctx context.Context) {
	defer close(tasks)
	defer close(IDch)
	for ID, task := range taskStorage.Tasks {
		if err := validateTask(*task); err != nil {
			continue
		}

		if err := validateTaskCanceled(*task); err != nil {
			continue
		}

		select {
		case <-ctx.Done():
			close(timeout)
			return

		case tasks <- task:
			select {
			case <-ctx.Done():
				close(timeout)
				return

			case IDch <- ID:
			}
		}
	}

	close(done)

}

func processing(task *tasks.Task, ID int, taskCtx context.Context, cancel context.CancelFunc, mu *sync.RWMutex) types.Result {
	var result types.Result
	result.ID = ID
	if err := validateTaskCanceled(*task); err != nil {
		result.Status = "task canceled"
		return result
	}
	(*task).MarkAs("running", mu)

	if err := validateTaskCanceled(*task); err != nil {
		result.Status = "task canceled"
		return result
	}
	amount, err := (*task).Handle(taskCtx)
	cancel()
	if err != nil {
		result.Status = "error"
		return result
	}
	result.Result = amount
	switch taskCtx.Err() {
	case context.Canceled:
		result.Status = "done"
		(*task).MarkAs("done", mu)

	case context.DeadlineExceeded:
		result.Status = "timeout"
		(*task).MarkAs("timeout", mu)
	}

	return result
}
