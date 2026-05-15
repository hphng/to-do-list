package command

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

const projectFile = "todos.json"

type Todo struct {
	Done  bool   `json:"done"`
	Title string `json:"title"`
}

type Project struct {
	Name  string `json:"name"`
	Todos []Todo `json:"todos,omitempty"`
}

func loadProject() (Project, error) {
	data, err := os.ReadFile(projectFile)
	if err != nil {
		return Project{}, err
	}
	var p Project
	if err := json.Unmarshal(data, &p); err != nil {
		return Project{}, err
	}
	return p, nil
}

func saveProject(p Project) error {
	data, err := json.MarshalIndent(p, "", "    ")
	if err != nil {
		return err
	}
	return os.WriteFile(projectFile, data, 0644)
}

func projectName(p Project) string {
	if p.Name == "" {
		return "Untitled"
	}
	return p.Name
}

func askCreateProject() {
	fmt.Printf("%sNo project found, create one first?%s (y/n) ",
		colorYellow, colorReset)
	reader := bufio.NewReader(os.Stdin)
	answer, _ := reader.ReadString('\n')
	answer = strings.TrimSpace(strings.ToLower(answer))
	if strings.HasPrefix(answer, "n") {
		os.Exit(0)
	}
	RunInit(nil)
}
