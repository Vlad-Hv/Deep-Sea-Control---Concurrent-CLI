package execution

import (
	"control/internal/service"
	"control/internal/ui"
	"fmt"
	"sync"
)

func Start(s *service.Service) {
	var isWorking bool
	var mu sync.Mutex
	for {
		ui.Menu()
		option, err := ui.MenuOption()

		if err != nil {
			fmt.Println(err)
			continue
		}

		if option == 6 {
			ui.Exit()
			return
		}
		switch option {
		case 1:
			err = Save(s)
			if err != nil {
				fmt.Println(err)
				continue
			}

		case 2:
			var status string
			mu.Lock()
			if err := validateIsWorking(isWorking); err != nil {
				fmt.Println(err)
				mu.Unlock()
			} else {
				go func() {
					isWorking = true
					mu.Unlock()
					status = work(s)
					ui.PrintStatus(status)
					mu.Lock()
					isWorking = false
					mu.Unlock()
				}()
			}

		case 3:
			err := taskStatus(s)
			if err != nil {
				fmt.Println(err)
				continue
			}

		case 4:
			err := cancelTaskByID(s)
			if err != nil {
				fmt.Println(err)
				continue
			}
		default:
			ui.IncorrectOption()
		}
	}
}
