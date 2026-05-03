package task

import "fmt"

func UsageList() {
	fmt.Println("usage:")
	fmt.Println("   task-cli list")
	fmt.Println("   task-cli list done")
	fmt.Println("   task-cli list in-progress")
	fmt.Println("   task-cli list todo")
}
