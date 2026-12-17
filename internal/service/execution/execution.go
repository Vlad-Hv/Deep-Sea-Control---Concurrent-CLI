package execution

import (
	"context"
	"control/internal/service"
	"control/internal/ui"
	"fmt"
	"sync"
	"time"
)

func Start(s *service.Service) {
	var isWorking bool
	var mu sync.Mutex
	var wg sync.WaitGroup
	cancelCtx, cancel := context.WithCancel(context.Background())
	for {
		ui.Menu()
		option, err := ui.MenuOption()

		if err != nil {
			fmt.Println(err)
			continue
		}

		if option == 6 {
			cancel()
			wg.Wait()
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
				wg.Go(func() {
					isWorking = true
					mu.Unlock()
					ctx, cancel := context.WithTimeout(cancelCtx, 100000*time.Millisecond)
					status = work(s, ctx, cancel)
					ui.PrintStatus(status)
					mu.Lock()
					isWorking = false
					mu.Unlock()
				})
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

		case 5:
			missionReport(s)

		default:
			ui.IncorrectOption()
		}
	}
}
