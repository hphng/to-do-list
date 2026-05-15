package command

import (
	"fmt"
	"os"
	"sort"
)

func RunList() {
	p, err := loadProject()
	if err != nil {
		if os.IsNotExist(err) {
			askCreateProject()
			return
		}
		fmt.Fprintf(os.Stderr, "%sAn error occurred while listing the todos.%s\n",
			colorRed, colorReset)
		os.Exit(1)
	}

	fmt.Printf("%s%s%14s%s\n", colorBold, colorBlue, projectName(p), colorReset)
	printTodos(p.Todos)
}

func printTodos(todos []Todo) {
	if len(todos) == 0 {
		fmt.Printf("%sCongrats! :)%s\n", colorGreen, colorReset)
		fmt.Println("There's nothing else to do.")
		return
	}

	sorted := make([]Todo, len(todos))
	copy(sorted, todos)
	sort.Slice(sorted, func(i, j int) bool {
		return !sorted[i].Done && sorted[j].Done
	})

	for _, t := range sorted {
		if t.Done {
			fmt.Printf(" %s%s ✓ %s  %s%s%s\n",
				colorBlack, bgGreen, colorReset, colorGreen, t.Title, colorReset)
		} else {
			fmt.Printf(" %s%s x %s  %s%s\n",
				colorBlack, bgWhite, colorReset, t.Title, colorReset)
		}
	}

	total := len(todos)
	done := 0
	for _, t := range todos {
		if t.Done {
			done++
		}
	}
	fmt.Printf("%s%2d items: %d completed, %d left%s\n",
		colorGray, total, done, total-done, colorReset)
}
