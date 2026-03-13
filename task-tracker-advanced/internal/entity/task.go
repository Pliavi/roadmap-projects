package entity

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"
)

type TaskStatus string

const (
	StatusTodo       TaskStatus = "todo"
	StatusInProgress TaskStatus = "in_progress"
	StatusDone       TaskStatus = "done"
)

type Task struct {
	ID        string     `json:"id"`
	Title     string     `json:"title"`
	Status    TaskStatus `json:"status"`
	CreatedAt string     `json:"created_at"`
	UpdatedAt string     `json:"updated_at"`
}

func NewTask(title string) Task {
	return Task{
		ID:        generateID(),
		Title:     title,
		Status:    StatusTodo,
		CreatedAt: getCurrentTime(),
		UpdatedAt: getCurrentTime(),
	}
}

func getCurrentTime() string {
	return time.Now().Format(time.RFC3339)
}

func generateID() string {
	const length = 16
	bytes := make([]byte, length/2) // length/2 because a hex char is 4 bits (1/2 byte)
	if _, err := rand.Read(bytes); err != nil {
		panic(err)
	}
	return hex.EncodeToString(bytes)
}

func ParseTaskStatus(status string) (TaskStatus, error) {
	switch status {
	case string(StatusTodo):
		return StatusTodo, nil
	case string(StatusInProgress):
		return StatusInProgress, nil
	case string(StatusDone):
		return StatusDone, nil
	default:
		return "", fmt.Errorf("invalid task status: %s", status)
	}
}
