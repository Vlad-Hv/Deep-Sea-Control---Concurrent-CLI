package execution

import (
	"context"
	"control/internal/service"
	"control/internal/service/tasks"
	"control/internal/service/tasks/types"
	process "control/internal/service/workingprocess"
	"control/internal/ui"
	"fmt"
	"sync"
	"time"
)

func Save(s *service.Service) error {
	option, err := ui.SaveType()
	if err != nil {
		return fmt.Errorf("can not save: %w", err)
	}
	switch option {
	case 1:
		message, handleTime, limitTime, err := ui.SaveMessageInfo()
		if err != nil {
			return err
		}
		//добавить обработку полученных стринг значений

		if err = ui.ValidateMessage(message); err != nil {
			return err
		}
		task := types.ModifyMessagesTask(message, handleTime, limitTime)

		if err = s.AddTask(&task); err != nil {
			return err
		}

		ui.AddSuccess()
	case 2:
		numbers, handleTime, limitTime, err := ui.SaveMeasurementsInfo()
		if err != nil {
			return err
		}

		if err = ui.ValidateNumbers(numbers); err != nil {
			return err
		}

		task := types.ModifySumTask(numbers, handleTime, limitTime)

		if err = s.AddTask(&task); err != nil {
			return nil
		}
		ui.AddSuccess()
	default:
		return errIncorrectOption
	}
	return nil
}

func work(s *service.Service) string {
	var status string
	tasks := make(chan *tasks.Task)
	IDch := make(chan int)
	done := make(chan struct{})
	var wg sync.WaitGroup
	taskList := s.Tasks()

	if err := validateWork(taskList); err != nil {
		status = "task list is empty"
		return status
	}

	ctx, cancel := context.WithTimeout(context.Background(), 1000*time.Millisecond)
	defer cancel()
	wg.Go(func() {
		process.Sender(tasks, taskList, IDch, done, ctx)
	})

	wg.Go(func() {
		status = process.Process(s, tasks, IDch, done, ctx)
	})

	wg.Wait()
	if status == "" {
		status = "All done"
	}
	return status
}

func taskStatus(s *service.Service) error {
	conditions, err := s.TasksStatus()
	if err != nil {
		return err
	}
	ui.PrintTasksStatus(conditions)
	return nil
}

/*func cancelTaskByID() error{

}*/
