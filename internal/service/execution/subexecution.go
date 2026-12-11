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

		if err = ui.ValidateMessage(message); err != nil {
			return err
		}

		ID := s.CreateID()
		task := types.ModifyMessagesTask(message, handleTime, limitTime, ID, &s.TaskStorage.Mu)

		if err = s.AddTask(&task, ID); err != nil {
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

		ID := s.CreateID()

		task := types.ModifySumTask(numbers, handleTime, limitTime, ID, &s.TaskStorage.Mu)

		if err = s.AddTask(&task, ID); err != nil {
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
	timeout := make(chan struct{})
	var wg sync.WaitGroup
	taskStorage := s.Tasks()

	if err := validateWork(taskStorage); err != nil {
		status = "task list is empty"
		return status
	}
	start := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), 100000*time.Millisecond)
	defer cancel()
	wg.Go(func() {
		process.Sender(tasks, taskStorage, IDch, done, timeout, ctx)
	})

	wg.Go(func() {
		status = process.Process(s, tasks, IDch, done, timeout, ctx)
	})

	wg.Wait()
	fmt.Println("result: ", time.Since(start))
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
	ID, err :=
}*/
