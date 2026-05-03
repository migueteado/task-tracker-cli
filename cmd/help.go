package cmd

import (
	"fmt"
	"os"
)

func Help(args []string) {
	if len(args) > 2 {
		PrintUsageHelp(args[2])
	} else {
		PrintHelp()
	}
}

func PrintHelp() {
	fmt.Println("Available commands:")
	for _, cmd := range Commands {
		fmt.Printf("   %-10s %s\n", cmd.Name, cmd.Description)
	}
	fmt.Println("Use task-cli help <command> for more information about that command")
}

func PrintUsageHelp(name string) {
	for _, cmd := range Commands {
		if cmd.Name == name {
			cmd.Usage()
			return
		}
	}
	fmt.Fprint(os.Stderr, "unknown command: %q\n", name)
	os.Exit(1)
}
