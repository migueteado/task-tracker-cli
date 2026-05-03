package cmd

import (
	"fmt"
	"os"

	"github.com/migueteado/task-tracker-cli/task"
)

func Execute() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: task-cli <command> [args]")
		fmt.Fprintln(os.Stderr, "Commands, greet, version, help")
		os.Exit(1)
	}

	switch os.Args[1] {
	case "greet":
		Greet(os.Args[2:])
	case "version":
		fmt.Println("task-cli v1.0.0")
	case "help":
		Help(os.Args)
	case "add":
		task.RunAdd(os.Args[2:])
	case "delete":
		task.RunDelete(os.Args[2:])
	case "update":
		task.RunUpdate(os.Args[2:])
	case "list":
		task.RunList(os.Args[2:])
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", os.Args[1])
		os.Exit(1)
	}
}
