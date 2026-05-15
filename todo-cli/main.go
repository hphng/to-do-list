package main

import (
	"fmt"
	"os"

	"todo-cli/command"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "%susage: %stodo %s<command>%s [options]\n",
			command.ColorRed, command.ColorBlue, command.ColorGreen, command.ColorReset)
		os.Exit(1)
	}

	cmd := os.Args[1]
	args := os.Args[2:]

	switch cmd {
	case "init":
		command.RunInit(args)
	case "list", "ls":
		command.RunList()
	case "add":
		command.RunAdd(args)
	case "remove", "rm":
		command.RunRemove(args)
	case "toggle", "tg":
		command.RunToggle(args)
	case "check":
		command.RunCheck(args)
	case "uncheck":
		command.RunUncheck(args)
	case "delete", "del":
		command.RunDelete()
	case "rename":
		command.RunRename(args)
	case "search":
		command.RunSearch(args)
	default:
		fmt.Fprintf(os.Stderr, "%sunknown command %s%s%s\n",
			command.ColorRed, command.ColorBlue, cmd, command.ColorReset)
		os.Exit(1)
	}
}
