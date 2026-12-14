package ui

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

func MenuOption() (int, error) {
	var option int
	askMenuOption()
	_, err := fmt.Scanln(&option)
	if err = validate(option, err); err != nil {
		return 0, err
	}

	return option, nil
}

func SaveType() (int, error) {
	var option int
	askSaveType()
	_, err := fmt.Scanln(&option)
	if err = validate(option, err); err != nil {
		return 0, err
	}

	return option, nil
}

func SaveMessageInfo() (string, int, int, error) {
	var handleTime, limitTime int

	reader := bufio.NewReader(os.Stdin)
	askSaveMessageInfo()
	message, err := reader.ReadString('\n')
	if err != nil && err != io.EOF {
		return "", 0, 0, fmt.Errorf("reading error: %w", err)
	}

	message = strings.TrimRight(message, "\r\n")

	if handleTime, limitTime, err = askTime(); err != nil {
		return "", 0, 0, err
	}

	return message, handleTime, limitTime, nil
	//теперь это передать в сейв и там перевести время в тип времени и сохранить это в нужный тип, тоже самое сделать со вторым типом, после создать интерфейс где-то в сервисе в тайпс и создать сторедж этого интерфейса и сохранять все в этот сторедж через сервисный метод
}

func SaveMeasurementsInfo() ([]int, int, int, error) {
	var handleTime, limitTime int
	reader := bufio.NewReader(os.Stdin)
	getNumbers()
	input, err := reader.ReadString('\n')
	if err != nil && err != io.EOF {
		return nil, 0, 0, fmt.Errorf("reading error: %w", err)
	}

	parts := strings.Fields(input)
	numbers := make([]int, 0, len(parts))
	for _, part := range parts {
		number, err := strconv.Atoi(part)
		if err != nil {
			return nil, 0, 0, fmt.Errorf("input error(u wrote latter or ',')")
		}

		numbers = append(numbers, number)
	}

	if handleTime, limitTime, err = askTime(); err != nil {
		return nil, 0, 0, err
	}

	return numbers, handleTime, limitTime, nil
}

func CancelID() (int, error) {
	var ID int
	getID()
	_, err := fmt.Scanln(&ID)
	err = validate(ID, err)
	if err != nil {
		return 0, err
	}

	return ID, nil
}

func askTime() (int, int, error) {
	var handleTime int
	var limitTime int

	askHandleTime()
	_, err := fmt.Scanln(&handleTime)
	if err = validate(handleTime, err); err != nil {
		return 0, 0, fmt.Errorf("can not get time: %w", err)
	}

	askLimitTime()
	_, err = fmt.Scanln(&limitTime)
	if err = validate(limitTime, err); err != nil {
		return 0, 0, fmt.Errorf("can not get time: %w", err)
	}

	return handleTime, limitTime, nil
}
