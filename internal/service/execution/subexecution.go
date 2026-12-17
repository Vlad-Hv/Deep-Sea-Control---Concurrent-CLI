package execution

import (
	"context"
	"control/internal/service"
	"control/internal/service/tasks"
	"control/internal/service/tasks/types"
	process "control/internal/service/workingprocess"
	"control/internal/ui"
	"errors"
	"fmt"
	"sync"
)

func Save(s *service.Service) error {
	option, err := ui.SaveType()
	if err != nil {
		return fmt.Errorf("can not save: %w", err)
	}
	mu := s.GetMutex()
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
		task := types.ModifyMessagesTask(message, handleTime, limitTime, ID, mu)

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

		task := types.ModifySumTask(numbers, handleTime, limitTime, ID, mu)

		if err = s.AddTask(&task, ID); err != nil {
			return nil
		}
		ui.AddSuccess()
	default:
		return errIncorrectOption
	}
	return nil
}

func work(s *service.Service, ctx context.Context, cancel context.CancelFunc) string {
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
	defer cancel()
	wg.Go(func() {
		process.Sender(tasks, taskStorage, IDch, done, timeout, ctx)
	})

	wg.Go(func() {
		status = process.Process(s, tasks, IDch, done, timeout, ctx)
	})

	wg.Wait()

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

func cancelTaskByID(s *service.Service) error {
	ID, err := ui.CancelID()
	var counter int
	if err != nil {
		return fmt.Errorf("can not cancel by ID: %w", err)
	}

	taskList := s.Tasks()
	for _, tasks := range taskList.Tasks {
		task, ok := tasks[ID]
		if !ok {
			continue
		} else {
			if err := validateCancel(task, s.GetMutex()); err != nil {
				fmt.Println(err)
				return nil
			} else {
				(*task).MarkAs("canceled")
				(*task).Cancel()
				ui.CanceledSuccesfully()
				counter++
			}
		}
	}

	if counter == 0 {
		return errors.New("incorrect ID")
	}

	return nil
}

func missionReport(s *service.Service) {
	done, timeout, other := s.MissionReport()
	var amount string
	results := [][]types.Result{
		done,
		timeout,
		other,
	}

	ui.MissionReport()
	for _, resultStorage := range results {
		for _, result := range resultStorage {
			if result.Status == "done" {
				amount = fmt.Sprint(result.Result)
			} else {
				amount = "-"
			}
			ui.ResultReport(result, amount)
		}
	}
}
