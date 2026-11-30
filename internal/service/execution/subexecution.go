package execution

import (
	"control/internal/service"
	"control/internal/service/tasks/types"
	"control/internal/ui"
	"fmt"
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

		if err = s.AddTask(task); err != nil {
			return err
		}

		ui.AddSuccess()
		fmt.Println(s.TaskStorage)
	case 2:
		numbers, handleTime, limitTime, err := ui.SaveMeasurementsInfo()
		if err != nil {
			return err
		}

		if err = ui.ValidateNumbers(numbers); err != nil {
			return err
		}

		task := types.ModifySumTask(numbers, handleTime, limitTime)

		if err = s.AddTask(task); err != nil {
			return nil
		}

		ui.AddSuccess()
		fmt.Println(s.TaskStorage)
	default:
		return errIncorrectOption
	}
	return nil
}
