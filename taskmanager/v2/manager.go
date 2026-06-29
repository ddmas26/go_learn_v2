package taskmanagerv2

import (
	"fmt"
	"sync"

	"github.com/google/uuid"
)

type Task struct {
	Id          uuid.UUID
	Name        string
	IsCompleted bool
}

type TaskManager struct {
	mu       sync.RWMutex
	taskList []Task
}

func (tm *TaskManager) AddTask(name string) Task {
	tm.mu.Lock()
	defer tm.mu.Unlock()
	id := uuid.New()
	input_name := name

	if input_name == "" {
		input_name = "Task undifined for now"
	}

	task := Task{
		Id:          id,
		Name:        input_name,
		IsCompleted: false,
	}

	tm.taskList = append(tm.taskList, task)
	return task
}

func (tm *TaskManager) GetAllTasks() {
	fmt.Println("Listing all tasks")

	for _, task := range tm.taskList {

		fmt.Printf("task id: %s, task Name: %s \n", task.Id, task.Name)
		fmt.Printf("Completed? %t\n", task.IsCompleted)
	}

}

func (tm *TaskManager) GetTasksList() []Task {
	tm.mu.RLock()
	defer tm.mu.RUnlock()
	result := make([]Task, len(tm.taskList))
	copy(result, tm.taskList)
	return result
}

func (tm *TaskManager) FindTask(id uuid.UUID) *Task {
	for i := range tm.taskList {
		if tm.taskList[i].Id == id {
			return &tm.taskList[i]
		}
	}
	return nil
}

func (tm *TaskManager) FindTaskByName(name string, channel chan Task) *Task {
	tm.mu.RLock()
	defer tm.mu.RUnlock()
	for i := range tm.taskList {
		if tm.taskList[i].Name == name {
			task := &tm.taskList[i]
			channel <- *task
			return &tm.taskList[i]
		}
	}
	return nil
}

func (tm *TaskManager) CompleteTask(id uuid.UUID) {

	tm.mu.Lock()
	defer tm.mu.Unlock()

	task := tm.FindTask(id)

	if task == nil || task.IsCompleted {
		fmt.Printf("task with id: %s not found or completed", id)
		return
	}

	task.IsCompleted = true
	fmt.Printf("Task %s marked as completed!\n", task.Name)
}
