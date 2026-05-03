package task

import (
	"fmt"
	"time"

	"github.com/migueteado/task-tracker-cli/file"
	"github.com/migueteado/task-tracker-cli/utils"
)

type TaskManager struct {
	FileManager *file.FileManager[[]Task]
}

func NewTaskManager() *TaskManager {
	fm := file.New[[]Task]("tasks.json")

	return &TaskManager{
		FileManager: fm,
	}
}

func CreateID(tasks []Task) uint {
	lastId := utils.Max(tasks, func(task Task) uint { return task.Id })

	return lastId + 1
}

func (tm *TaskManager) AddTask(description string, input UpdateTaskInput) (Task, error) {
	tasks, err := tm.FileManager.ReadFile()

	if err != nil {
		return Task{}, err
	}

	task := Task{
		Id:          CreateID(tasks),
		Description: description,
		Status:      "todo",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	if input.Status != nil {
		task.Status = *input.Status
	}

	tasks = append(tasks, task)

	err = tm.FileManager.WriteFile(tasks)
	if err != nil {
		return Task{}, err
	}

	return task, nil
}

func (tm *TaskManager) DeleteTask(id uint) (Task, error) {
	tasks, err := tm.FileManager.ReadFile()

	if err != nil {
		return Task{}, err
	}

	var task Task
	found := false
	for i, t := range tasks {
		if t.Id == id {
			found = true
			task = t
			tasks = append(tasks[:i], tasks[i+1:]...)
			break
		}
	}

	if !found {
		return Task{}, fmt.Errorf("task with id %d not found", id)
	}

	err = tm.FileManager.WriteFile(tasks)
	if err != nil {
		return Task{}, err
	}

	return task, nil
}

func (tm *TaskManager) UpdateTask(id uint, input UpdateTaskInput) (Task, Task, error) {
	tasks, err := tm.FileManager.ReadFile()

	if err != nil {
		return Task{}, Task{}, err
	}

	var oldTask, newTask Task
	found := false
	for i, t := range tasks {
		if t.Id == id {
			found = true

			oldTask = tasks[i]

			if input.Description != nil {
				tasks[i].Description = *input.Description
			}

			if input.Status != nil {
				tasks[i].Status = *input.Status
			}

			tasks[i].UpdatedAt = time.Now()

			newTask = tasks[i]

			break
		}
	}

	if !found {
		return Task{}, Task{}, fmt.Errorf("task with id %d not found", id)
	}

	err = tm.FileManager.WriteFile(tasks)
	if err != nil {
		return Task{}, Task{}, err
	}

	return oldTask, newTask, nil
}

func (tm *TaskManager) ListTasks(filter string) ([]Task, error) {
	var filteredTasks []Task
	tasks, err := tm.FileManager.ReadFile()

	if err != nil {
		return []Task{}, err
	}

	if filter != "" {
		for _, task := range tasks {
			if task.Status == filter {
				filteredTasks = append(filteredTasks, task)
			}
		}
		return filteredTasks, nil
	}

	return tasks, nil
}
