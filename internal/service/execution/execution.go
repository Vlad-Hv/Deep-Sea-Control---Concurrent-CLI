package execution

import (
	"control/internal/service"
	"control/internal/ui"
	"fmt"
)

func Start(s *service.Service) {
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
			go func() {
				status = work(s)
				ui.PrintStatus(status)
			}()

		case 3:
			err := taskStatus(s)
			if err != nil {
				fmt.Println(err)
				continue
			}
		default:
			ui.IncorrectOption()
		}
	}
}
