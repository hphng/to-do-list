package command

import (
	"fmt"
	"os"
	"strings"
)

func RunSearch(args []string) {
	if len(args) == 0 {
		fmt.Printf("%sUsage: todo search <keyword>%s\n", colorRed, colorReset)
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
	var results []Todo
	for _, t := range p.Todos {
		if strings.Contains(strings.ToLower(t.Title), query) {
			results = append(results, t)
		}
	}

	fmt.Printf("%s%s%14s%s\n", colorBold, colorBlue, projectName(p), colorReset)
	printTodos(results)
}
