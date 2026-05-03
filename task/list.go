package task

import (
	"fmt"
	"os"

	"github.com/migueteado/task-tracker-cli/validate"
)

func UsageList() {
	fmt.Println("usage:")
	fmt.Println("   task-cli list")
	fmt.Println("   task-cli list done")
	fmt.Println("   task-cli list in-progress")
	fmt.Println("   task-cli list todo")
}

func RunList(args []string) {
	var filter string
	if len(args) > 0 {
		status := args[0]
		if status != "" {

			normalizedStatus, err := validate.ParseStatus(status)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				return
			}
			filter = normalizedStatus
		}
	}

	tm := NewTaskManager()
	tasks, err := tm.ListTasks(filter)

	if err != nil {
		fmt.Println(fmt.Errorf("list tasks: %w", err))
		return
	}

	if len(tasks) < 1 && filter != "" {
		fmt.Printf("No tasks found with status %s\n", filter)
	} else if len(tasks) < 1 {
		fmt.Println("No tasks found")
	} else {
		if filter != "" {
			fmt.Printf("Tasks with status [%s]:\n", filter)
		} else {
			fmt.Println("Tasks:")
		}
		for _, task := range tasks {
			fmt.Printf("   %d: [%s] %q\n", task.Id, task.Status, task.Description)
		}
	}
}
