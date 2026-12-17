package ui

import (
	"control/internal/service/tasks/types"
	"fmt"
)

func Menu() {
	fmt.Println("=== DEEP SEA CONTROL ===")
	fmt.Println("1. Add task")
	fmt.Println("2. Start processing")
	fmt.Println("3. Show task status")
	fmt.Println("4. Cancel task")
	fmt.Println("5. Show mission report")
	fmt.Println("6. Exit")
}

func IncorrectOption() {
	fmt.Println("incorrect option")
}

func Exit() {
	fmt.Println("You left the programm")
}

func AddSuccess() {
	fmt.Println("Task added succesfully!")
}

func PrintStatus(status string) {
	fmt.Println(status)
}

func CanceledSuccesfully() {
	fmt.Println("canceled sucessfully")
}
func PrintTasksStatus(tasksStatus map[int]string) {
	fmt.Println("===Tasks Status===")
	for ID, task := range tasksStatus {
		fmt.Printf("%v: %v\n", ID, task)
	}
}

func ResultReport(status types.Result, result string) {
	fmt.Println("ID:", status.ID)
	fmt.Println("Result:", result)
	fmt.Println("Status:", status.Status, "\n")
}

func MissionReport() {
	fmt.Println("===Mission Report===")
}

func getID() {
	fmt.Print("Enter task ID to cancel: ")
}
func getNumbers() {
	fmt.Print("Enter please numbers without ',':")
}

func askMenuOption() {
	fmt.Print("Choose the option: ")
}

func askSaveType() {
	fmt.Print("===Task Type===\n1. Analyze message\n2. Calculate measurements\n")
}

func askSaveMessageInfo() {
	fmt.Print("Enter message please: ")
}

func askHandleTime() {
	fmt.Print("Well, enter please artificial handle time: ")
}

func askLimitTime() {
	fmt.Print("Well, enter please limit time: ")
}
