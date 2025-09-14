package usecase

import (
	"time"
	"todo-app/internal/models"
)

// TaskUsecase defines the interface for task operations
type TaskUsecase interface {
	AddTask(title, description, priority string, dueDate *time.Time) (*models.Task, error)
	GetTasks(filter models.TaskFilter, sortBy string) ([]*models.Task, error)
	UpdateTask(id int, title, description, priority string, dueDate *time.Time) (*models.Task, error)
	ToggleTask(id int) (*models.Task, error)
	DeleteTask(id int) error
	GetTaskStats() (*models.TaskStats, error)
}