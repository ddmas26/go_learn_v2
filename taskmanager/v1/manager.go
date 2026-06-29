package taskmanagerv1

import (
	"fmt"

	"github.com/google/uuid"
)

type Task struct {
	Id          uuid.UUID
	Name        string
	IsCompleted bool
}

var taskList []Task

func GetAllTasks() {

	for _, task := range taskList {

		fmt.Printf("task id: %s, task Name: %s \n", task.Id, task.Name)
		fmt.Printf("Completed? %t\n", task.IsCompleted)
	}

}

func AddTask(name string) {
	id := uuid.New()

	task := Task{
		Id:          id,
		IsCompleted: false,
	}
	if name == "" {
		taskCounts := len(taskList)
		newCount := taskCounts + 1
		name = fmt.Sprintf("Task %d", newCount)
		task.Name = name
	} else {
		task.Name = name
	}

	taskList = append(taskList, task)
}

func findTask(id uuid.UUID) *Task {
	for i := range taskList {
		if taskList[i].Id == id {
			return &taskList[i]
		}
	}
	return nil
}

func CompleteTask(id uuid.UUID) {

	task := findTask(id)

	if task == nil || task.IsCompleted {
		fmt.Printf("task with id: %s not found or completed", id)
		return
	}

	task.IsCompleted = true
	fmt.Printf("Task %s marked as completed!\n", task.Name)
}
