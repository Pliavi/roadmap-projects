package main

import (
	"fmt"
	"os"
	"task-tracker/internal/entity"
	"task-tracker/internal/service"
)

func main() {
	fileManager := service.NewTaskFileManager(nil)
	taskManager := service.NewTaskManager(fileManager)

	cliArgs := os.Args[1:]

	if len(cliArgs) == 0 {
		printUsage()
		return
	}

	switch cliArgs[0] {
	case "add":
		if len(cliArgs) < 2 {
			fmt.Println("Error: Task title is required")
			return
		}
		taskManager.CreateTask(cliArgs[1])
	case "list":
		if len(cliArgs) == 1 {
			taskManager.GetAllTasks()
		} else {
			status, err := entity.ParseTaskStatus(cliArgs[1])
			if err != nil {
				fmt.Println("Error:", err)
				return
			}

			taskManager.GetTasksByStatus(status)
		}
	case "update":
		if len(cliArgs) < 3 {
			fmt.Println("Error: Task ID and new title are required")
			return
		}
		taskManager.UpdateTaskTitle(cliArgs[1], cliArgs[2])
	case "mark":
		if len(cliArgs) < 3 {
			fmt.Println("Error: Task ID and new status are required")
			return
		}
		status, err := entity.ParseTaskStatus(cliArgs[2])
		if err != nil {
			fmt.Println("Error:", err)
			return
		}
		taskManager.UpdateTaskStatus(cliArgs[1], status)
	case "delete":
		if len(cliArgs) < 2 {
			fmt.Println("Error: Task ID is required")
			return
		}
		taskManager.DeleteTask(cliArgs[1])
	case "clear":
		fileManager.DeleteTaskFile()
		fmt.Println("All tasks have been deleted.")
	default:
		printUsage()
	}
}

func printUsage() {
	usage := `Usage:
	task-tracker [command] [arguments]
	Commands:
		add [title] - Create a new task with the given title
		
		list - List all tasks
		list [status] - List all tasks or tasks by status (todo, in_progress, done)
		
		update [id] [new_title] - Update the title of a task by ID

		mark [id] [status] - Update the status of a task by ID (todo, in_progress, done)
		
		delete [id] - Delete a task by ID

		clear - Delete all tasks
	`

	fmt.Print(usage)
}
