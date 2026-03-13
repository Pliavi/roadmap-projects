package service

import (
	"fmt"
	"task-tracker/internal/entity"
	"time"
)

type TaskManager struct {
	fileManager *TaskFileManager
}

func NewTaskManager(fileManager *TaskFileManager) *TaskManager {
	return &TaskManager{fileManager: fileManager}
}

func (tm *TaskManager) GetAllTasks() {
	tasks, err := tm.fileManager.ReadTasksFromJSON()
	if err != nil {
		fmt.Println("Error reading tasks:", err)
		return
	}

	for _, task := range tasks {
		fmt.Printf(
			"ID: %s, Title: %s, Status: %s, CreatedAt: %s, UpdatedAt: %s\n",
			task.ID, task.Title, task.Status, task.CreatedAt, task.UpdatedAt,
		)
	}
}

func (tm *TaskManager) GetTasksByStatus(status entity.TaskStatus) {
	tasks, err := tm.fileManager.ReadTasksFromJSON()
	if err != nil {
		fmt.Println("Error reading tasks:", err)
		return
	}

	for _, task := range tasks {
		if task.Status == status {
			fmt.Printf(
				"ID: %s, Title: %s, Status: %s, CreatedAt: %s, UpdatedAt: %s\n",
				task.ID, task.Title, task.Status, task.CreatedAt, task.UpdatedAt,
			)
		}
	}
}

func (tm *TaskManager) CreateTask(title string) {
	tasks, err := tm.fileManager.ReadTasksFromJSON()
	if err != nil {
		fmt.Println("Error reading tasks:", err)
		return
	}

	newTask := entity.NewTask(title)

	tm.fileManager.WriteTasksToJSON(append(tasks, newTask))
}

func (tm *TaskManager) UpdateTaskTitle(taskID string, title string) {
	tasks, err := tm.fileManager.ReadTasksFromJSON()
	if err != nil {
		fmt.Println("Error reading tasks:", err)
		return
	}

	for i, task := range tasks {
		if task.ID == taskID {
			tasks[i].Title = title
			tasks[i].UpdatedAt = time.Now().Format(time.RFC3339)
			break
		}
	}

	tm.fileManager.WriteTasksToJSON(tasks)
}

func (tm *TaskManager) UpdateTaskStatus(taskID string, status entity.TaskStatus) {
	tasks, err := tm.fileManager.ReadTasksFromJSON()
	if err != nil {
		fmt.Println("Error reading tasks:", err)
		return
	}

	for i, task := range tasks {
		if task.ID == taskID {
			tasks[i].Status = status
			tasks[i].UpdatedAt = time.Now().Format(time.RFC3339)
			break
		}
	}

	tm.fileManager.WriteTasksToJSON(tasks)
}

func (tm *TaskManager) DeleteTask(taskID string) {
	tasks, err := tm.fileManager.ReadTasksFromJSON()
	if err != nil {
		fmt.Println("Error reading tasks:", err)
		return
	}

	for i, task := range tasks {
		if task.ID == taskID {
			tasks = append(tasks[:i], tasks[i+1:]...)
			break
		}
	}

	tm.fileManager.WriteTasksToJSON(tasks)
}
