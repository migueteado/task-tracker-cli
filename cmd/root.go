package cmd

import (
	"fmt"
	"os"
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
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", os.Args[1])
		os.Exit(1)
	}
}
