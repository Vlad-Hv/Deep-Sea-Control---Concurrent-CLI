package main

import (
	"control/internal/service"
	"control/internal/service/execution"
	"control/internal/storage"
)

func main() {
	taskStorage := storage.CreateTaskStorage()
	resultStorage := storage.CreateResultStorage()
	service := service.NewService(taskStorage, resultStorage)
	execution.Start(service)
}
