package main

import (
	"control/internal/service"
	"control/internal/service/execution"
	"control/internal/storage"
	"fmt"
)

func main() {
	taskStorage := storage.CreateTaskStorage()
	resultStorage := storage.CreateResultStorage()
	service := service.NewService(taskStorage, resultStorage)
	execution.Start(service)

	fmt.Println(resultStorage)
	fmt.Println(taskStorage)
}
