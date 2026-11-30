package ui

import (
	"errors"
	"strings"
)

var (
	errInvalidType   = errors.New("invalid option type")
	errInvalidOption = errors.New("invalid option")
	errEmptyMessage  = errors.New("message must not be empty")
	errNoNumbers     = errors.New("numbers slice is empty")
)

func validate(option int, err error) error {
	if err != nil {
		return errInvalidType
	}

	if option <= 0 {
		return errInvalidOption
	}

	return nil
}

func ValidateMessage(message string) error {
	if strings.TrimSpace(message) == "" {
		return errEmptyMessage
	}

	return nil
}

func ValidateNumbers(numbers []int) error {
	if len(numbers) == 0 {
		return errNoNumbers
	}

	return nil
}
