package cmd

import "github.com/migueteado/task-tracker-cli/task"

type Command struct {
	Name        string
	Description string
	Usage       func()
}

var Commands = []Command{
	{
		Name:        "add",
		Description: "Add a new task",
		Usage:       task.UsageAdd,
	},
	{
		Name:        "update",
		Description: "Update a task",
		Usage:       task.UsageUpdate,
	},
	{
		Name:        "delete",
		Description: "Delete a task",
		Usage:       task.UsageDelete,
	},
	{
		Name:        "mark",
		Description: "Change a task status",
		Usage:       task.UsageMark,
	},
	{
		Name:        "list",
		Description: "List tasks",
		Usage:       task.UsageList,
	},
	{
		Name:        "version",
		Description: "Displays current version",
		Usage:       UsageVersion,
	},
}
