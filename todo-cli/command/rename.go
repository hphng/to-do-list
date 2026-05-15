package command

import (
	"fmt"
	"os"
	"strings"
)

func RunRename(args []string) {
	if len(args) == 0 {
		fmt.Printf("%sUsage: todo rename <new-name>%s\n", colorRed, colorReset)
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

	newName := strings.Join(args, " ")
	p.Name = newName
	if err := saveProject(p); err != nil {
		fmt.Fprintf(os.Stderr, "%sAn error occurred while saving.%s\n", colorRed, colorReset)
		os.Exit(1)
	}
	fmt.Printf("The project has been renamed to %s%s%s.\n", colorGreen, newName, colorReset)
}
