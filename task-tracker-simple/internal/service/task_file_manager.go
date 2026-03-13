package service

import (
	"encoding/json"
	"os"
	"task-tracker/internal/entity"
)

var tasksFilePath = "tasks.json"

type TaskFileManager struct {
	path string
}

func NewTaskFileManager(path *string) *TaskFileManager {
	if path == nil {
		path = &tasksFilePath
	}
	return &TaskFileManager{path: *path}
}

func (c *TaskFileManager) ReadTasksFromJSON() ([]entity.Task, error) {
	data, err := os.ReadFile(c.path)
	if err != nil {
		if os.IsNotExist(err) {
			err := c.CreateTaskFile()
			if err != nil {
				return nil, err
			}
			return []entity.Task{}, nil
		}
		return nil, err
	}

	var tasks []entity.Task
	err = json.Unmarshal(data, &tasks)
	if err != nil {
		return nil, err
	}

	return tasks, nil
}

func (c *TaskFileManager) CreateTaskFile() error {
	_, err := os.Create(c.path)
	if err != nil {
		return err
	}

	return nil
}

func (c *TaskFileManager) WriteTasksToJSON(tasks []entity.Task) error {
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return err
	}

	err = os.WriteFile(c.path, data, 0644)
	if err != nil {
		return err
	}

	return nil
}

func (c *TaskFileManager) DeleteTaskFile() error {
	err := os.Remove(c.path)
	if err != nil {
		return err
	}

	return nil
}
