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

func Process(s *service.Service, taskList <-chan *tasks.Task, IDch <-chan int, done <-chan struct{}, timeout <-chan struct{}, ctx context.Context) string {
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
					switch ctx.Err() {
					case context.Canceled:
						finishStatus = "All done"

					case context.DeadlineExceeded:
						finishStatus = "full context timeout"
					}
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

						case <-timeout:
							finishStatus = "full context timeout"

						case <-ctx.Done():
							switch ctx.Err() {
							case context.Canceled:
								finishStatus = "All done"

							case context.DeadlineExceeded:
								finishStatus = "full context timeout"
							}
						}

						return
					}
					select {
					case <-ctx.Done():
						mu.Lock()
						switch ctx.Err() {
						case context.Canceled:
							finishStatus = "All done"

						case context.DeadlineExceeded:
							finishStatus = "full context timeout"
						}
						mu.Unlock()
						return

					case ID := <-IDch:
						taskCtx, cancel := context.WithTimeout(ctx, (*task).ReturnLimitTime())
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
							result = processing(task, ID, taskCtx, cancel, s.GetMutex())
							cancel()
						}

						s.SaveResult(result)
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
sender:
	for _, taskList := range taskStorage.Tasks {
		for ID, task := range taskList {
			if err := validateTask(*task, &taskStorage.Mu); err != nil {
				continue sender
			}

			select {
			case <-ctx.Done():
				switch ctx.Err() {
				case context.Canceled:

				case context.DeadlineExceeded:
					close(timeout)
				}
				return

			case tasks <- task:
				select {
				case <-ctx.Done():
					switch ctx.Err() {
					case context.Canceled:

					case context.DeadlineExceeded:
						close(timeout)
					}
					return

				case IDch <- ID:
				}
			}
		}
	}

	close(done)
}

func processing(task *tasks.Task, ID int, taskCtx context.Context, cancel context.CancelFunc, mu *sync.RWMutex) types.Result {
	var result types.Result
	result.ID = ID
	if err := validateTaskCanceled(*task, mu); err != nil {
		result.Status = "canceled"
		return result
	}
	(*task).MarkAs("running")

	if err := validateTaskCanceled(*task, mu); err != nil {
		result.Status = "canceled"
		return result
	}
	amount, err := (*task).Handle(taskCtx)
	cancel()
	if err != nil {
		result.Status = "error"
		(*task).MarkAs("error")
		return result
	}
	if err := validateTaskCanceled(*task, mu); err != nil {
		result.Status = "canceled"
		return result
	}

	result.Result = amount
	switch taskCtx.Err() {
	case context.Canceled:
		result.Status = "done"
		(*task).MarkAs("done")

	case context.DeadlineExceeded:
		result.Status = "timeout"
		(*task).MarkAs("timeout")
	}

	return result
}
