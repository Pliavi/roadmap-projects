package port

type TaskManagerRepo interface {
	GetAllTasks()
	GetTasksByStatus(status string)
	CreateTask(title string)
	UpdateTaskTitle(taskID string, title string)
	UpdateTaskStatus(taskID string, status string)
	DeleteTask(taskID string)
}
