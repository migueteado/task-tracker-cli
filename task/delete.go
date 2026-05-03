package task

import (
	"fmt"
	"strconv"
)

func UsageDelete() {
	fmt.Println("usage:")
	fmt.Println("   task-cli delete [task ID]")
}

func RunDelete(args []string) {
	if len(args) < 1 {
		UsageDelete()
		return
	}

	providedId, err := strconv.ParseUint(args[0], 10, 0)

	if err != nil {
		fmt.Println(fmt.Errorf("error parsing id: %w", err))
		return
	}

	id := uint(providedId)

	tm := NewTaskManager()
	task, err := tm.DeleteTask(id)

	if err != nil {
		fmt.Println(fmt.Errorf("delete task: %w", err))
		return
	}

	fmt.Printf("Deleted: [%d] %q\n", task.Id, task.Description)
}
