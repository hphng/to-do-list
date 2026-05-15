package command

import (
	"fmt"
	"os"
	"strings"
)

func RunToggle(args []string) {
	runToggleBase(args, func(t *Todo) { t.Done = !t.Done })
}

func runToggleBase(args []string, applyFn func(*Todo)) {
	if len(args) == 0 {
		fmt.Printf("%sUsage: todo toggle <title|--all>%s\n", colorRed, colorReset)
		os.Exit(1)
	}

	p, err := loadProject()
	if err != nil {
		if os.IsNotExist(err) {
			askCreateProject()
			p, err = loadProject()
			if err != nil {
				os.Exit(1)
			}
		} else {
			fmt.Fprintf(os.Stderr, "%sAn error occurred.%s\n", colorRed, colorReset)
			os.Exit(1)
		}
	}

	if len(p.Todos) == 0 {
		fmt.Printf("%sThere are no items in the list.%s\n", colorGray, colorReset)
		return
	}

	if args[0] == "--all" || args[0] == "-a" {
		for i := range p.Todos {
			applyFn(&p.Todos[i])
		}
	} else {
		query := strings.ToLower(strings.Join(args, " "))
		found := false
		for i, t := range p.Todos {
			if strings.Contains(strings.ToLower(t.Title), query) {
				applyFn(&p.Todos[i])
				found = true
			}
		}
		if !found {
			fmt.Printf("%sUnknown item \"%s\"%s\n", colorYellow, strings.Join(args, " "), colorReset)
			return
		}
	}

	if err := saveProject(p); err != nil {
		fmt.Fprintf(os.Stderr, "%sAn error occurred while saving.%s\n", colorRed, colorReset)
		os.Exit(1)
	}
}
