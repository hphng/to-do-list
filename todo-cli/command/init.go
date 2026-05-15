package command

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func RunInit(args []string) {
	if _, err := os.Stat(projectFile); err == nil {
		p, _ := loadProject()
		fmt.Printf("%sA project called %s%s%s already exists, erase it?%s (y/n) ",
			colorYellow, colorGreen, projectName(p), colorYellow, colorReset)
		reader := bufio.NewReader(os.Stdin)
		answer, _ := reader.ReadString('\n')
		answer = strings.TrimSpace(strings.ToLower(answer))
		if strings.HasPrefix(answer, "n") {
			os.Exit(0)
		}
	}

	cwd, _ := os.Getwd()
	folderName := filepath.Base(cwd)

	fmt.Printf("%sProject name%s: (%s%s%s) ",
		colorBlue, colorReset, colorGreen, folderName, colorReset)
	reader := bufio.NewReader(os.Stdin)
	name, _ := reader.ReadString('\n')
	name = strings.TrimSpace(name)
	if name == "" {
		name = folderName
	}

	p := Project{Name: name}
	if err := saveProject(p); err != nil {
		fmt.Fprintf(os.Stderr, "%sAn error occurred while initializing the project.%s\n",
			colorRed, colorReset)
		os.Exit(1)
	}
	fmt.Printf("The project %s%s%s has been created.\n", colorGreen, name, colorReset)
}
