package command

import (
	"fmt"
	"os"
	"strings"
)

func RunRemove(args []string) {
	if len(args) == 0 {
		fmt.Printf("%sUsage: todo remove <title>%s\n", colorRed, colorReset)
		os.Exit(1)
	}

	p, err := loadProject()
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Printf("%sNo project found%s\n", colorRed, colorReset)
			os.Exit(1)
		}
		fmt.Fprintf(os.Stderr, "%sAn error occurred.%s\n", colorRed, colorReset)
		os.Exit(1)
	}

	query := strings.ToLower(strings.Join(args, " "))
	var kept []Todo
	removed := 0
	for _, t := range p.Todos {
		if strings.Contains(strings.ToLower(t.Title), query) {
			removed++
		} else {
			kept = append(kept, t)
		}
	}

	if removed == 0 {
		fmt.Printf("%sUnknown item \"%s\"%s\n", colorYellow, strings.Join(args, " "), colorReset)
		return
	}

	p.Todos = kept
	if err := saveProject(p); err != nil {
		fmt.Fprintf(os.Stderr, "%sAn error occurred while saving.%s\n", colorRed, colorReset)
		os.Exit(1)
	}
}
