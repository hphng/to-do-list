package command

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func RunDelete() {
	p, err := loadProject()
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Printf("%sNo project found%s\n", colorRed, colorReset)
			os.Exit(1)
		}
		fmt.Fprintf(os.Stderr, "%sAn error occurred.%s\n", colorRed, colorReset)
		os.Exit(1)
	}

	name := projectName(p)
	fmt.Printf("%sDelete the project %s%s%s?%s (y/n) ",
		colorYellow, colorGreen, name, colorYellow, colorReset)
	reader := bufio.NewReader(os.Stdin)
	answer, _ := reader.ReadString('\n')
	answer = strings.TrimSpace(strings.ToLower(answer))
	if strings.HasPrefix(answer, "n") {
		os.Exit(0)
	}

	if err := os.Remove(projectFile); err != nil {
		fmt.Fprintf(os.Stderr, "%sAn error occurred while deleting the project.%s\n",
			colorRed, colorReset)
		os.Exit(1)
	}
	fmt.Printf("The project %s%s%s has been deleted.\n", colorGreen, name, colorReset)
}
