package task

import "fmt"

func UsageMark() {
	fmt.Println("usage:")
	fmt.Println("   task-cli mark done [task ID]")
	fmt.Println("   task-cli mark in-progress [task ID]")
	fmt.Println("   task-cli mark todo [task ID]")
}
