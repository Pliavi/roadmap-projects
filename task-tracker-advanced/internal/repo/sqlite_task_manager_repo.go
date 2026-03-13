package repo

import 

type SQLiteTaskManagerRepo struct {
	db *SQLiteDB
}

func NewSQLiteTaskManagerRepo() *SQLiteTaskManagerRepo {
	return &SQLiteTaskManagerRepo{}
}

func (r *SQLiteTaskManagerRepo) GetAllTasks() {}

func (r *SQLiteTaskManagerRepo) GetTasksByStatus(status string) {}

func (r *SQLiteTaskManagerRepo) CreateTask(title string) {}

func (r *SQLiteTaskManagerRepo) UpdateTaskTitle(taskID string, title string) {}

func (r *SQLiteTaskManagerRepo) UpdateTaskStatus(taskID string, status string) {}

func (r *SQLiteTaskManagerRepo) DeleteTask(taskID string) {}
