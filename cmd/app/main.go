package main

import (
	"control/internal/service"
	"control/internal/service/execution"
	"control/internal/storage"
)

func main() {
	taskStorage := storage.Create()
	service := service.NewService(taskStorage)
	execution.Start(service)
}
