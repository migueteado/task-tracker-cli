package task

import (
	"fmt"
	"os"
	"strconv"

	"github.com/migueteado/task-tracker-cli/validate"
)

func UsageMark() {
	fmt.Println("usage:")
	fmt.Println("   task-cli mark [task ID] done")
	fmt.Println("   task-cli mark [task ID] in-progress")
	fmt.Println("   task-cli mark [task ID] todo")
}

func RunMark(args []string) {
	if len(args) < 1 {
		UsageMark()
		os.Exit(1)
	}

	providedId, err := strconv.ParseUint(args[0], 10, 0)
	if err != nil {
		fmt.Println(fmt.Errorf("error parsing id: %w", err))
		return
	}

	status := args[0]
	if status == "" {
		fmt.Fprintln(os.Stderr, "error: status cannot be empty")
		UsageMark()
		return
	}

	normalizedStatus, err := validate.ParseStatus(status)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return
	}

	id := uint(providedId)
	input := UpdateTaskInput{
		Status: &normalizedStatus,
	}

	tm := NewTaskManager()
	_, newTask, err := tm.UpdateTask(id, input)
	if err != nil {
		fmt.Println(fmt.Errorf("mark task: %w", err))
		return
	}

	fmt.Printf("Marked: [%d] %q as %s\n", id, newTask.Description, newTask.Status)
}
