package task

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/migueteado/task-tracker-cli/validate"
)

func UsageUpdate() {
	fmt.Println("usage: ")
	fmt.Println("   task-cli update [task ID] [task description]")
}

func RunUpdate(args []string) {
	if len(args) < 1 {
		UsageUpdate()
		return
	}

	fs := flag.NewFlagSet("update", flag.ExitOnError)
	status := fs.String("status", "", "Status done")
	fs.Usage = UsageUpdate

	providedId, err := strconv.ParseUint(args[0], 10, 0)
	if err != nil {
		fmt.Println(fmt.Errorf("error parsing id: %w", err))
		return
	}

	description := strings.TrimSpace(args[1])
	if description == "" {
		fmt.Fprintln(os.Stderr, "error: description cannot be empty")
		UsageUpdate()
		return
	}

	fs.Parse(args[2:]) // Parse flags from the rest of the args

	id := uint(providedId)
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
	oldTask, newTask, err := tm.UpdateTask(id, input)
	if err != nil {
		fmt.Println(fmt.Errorf("update task: %w", err))
		return
	}

	fmt.Printf("Updated: [%d] %q -> %q\n", id, oldTask.Description, newTask.Description)
}
