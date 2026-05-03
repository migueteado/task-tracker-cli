package task

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/migueteado/task-tracker-cli/validate"
)

func UsageAdd() {
	fmt.Println("usage:")
	fmt.Println("   task-cli add [task description]")
}

func RunAdd(args []string) {
	if len(args) < 1 {
		UsageAdd()
		return
	}

	fs := flag.NewFlagSet("add", flag.ExitOnError)
	status := fs.String("status", "", "Status done")
	fs.Usage = UsageUpdate

	description := strings.TrimSpace(args[0])
	if description == "" {
		fmt.Fprintln(os.Stderr, "error: description cannot be empty")
		UsageAdd()
		return
	}

	fs.Parse(args[1:]) // Parse flags from the rest of the args

	input := UpdateTaskInput{
		Description: &description,
	}

	if status != nil && (*status) != "" {
		normalizedStatus, err := validate.ParseStatus(*status)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return
		}
		fs.Visit(func(f *flag.Flag) {
			switch f.Name {
			case "status":
				input.Status = &normalizedStatus
			}
		})
	}

	tm := NewTaskManager()
	task, err := tm.AddTask(description, input)
	if err != nil {
		fmt.Println(fmt.Errorf("add task: %w", err))
		return
	}

	fmt.Printf("Added: [%d] %q\n", task.Id, task.Description)
}
