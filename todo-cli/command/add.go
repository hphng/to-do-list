package command

import (
	"fmt"
	"os"
	"strings"
)

func RunAdd(args []string) {
	if len(args) == 0 {
		fmt.Printf("%sEmpty item ignored%s\n", colorGray, colorReset)
		os.Exit(0)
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
			fmt.Fprintf(os.Stderr, "%sAn error occurred while reading the project.%s\n",
				colorRed, colorReset)
			os.Exit(1)
		}
	}

	input := strings.Join(args, " ")
	for _, title := range strings.Split(input, ",") {
		title = strings.TrimSpace(title)
		if title != "" {
			p.Todos = append(p.Todos, Todo{Done: false, Title: title})
		}
	}

	if err := saveProject(p); err != nil {
		fmt.Fprintf(os.Stderr, "%sAn error occurred while saving.%s\n", colorRed, colorReset)
		os.Exit(1)
	}
}
