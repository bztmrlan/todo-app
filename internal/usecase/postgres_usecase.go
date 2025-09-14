package usecase

import (
	"time"
	"todo-app/internal/models"
	"todo-app/internal/service"
)

// PostgresUsecase implements TaskUsecase using PostgreSQL database
type PostgresUsecase struct {
	service service.TaskService
}

// NewTaskUsecase creates a new PostgreSQL-based usecase
func NewTaskUsecase(svc service.TaskService) TaskUsecase {
	return &PostgresUsecase{
		service: svc,
	}
}

func (u *PostgresUsecase) AddTask(title, description, priority string, dueDate *time.Time) (*models.Task, error) {
	req := &models.CreateTaskRequest{
		Title:       title,
		Description: description,
		Priority:    priority,
		DueDate:     dueDate,
	}
	
	return u.service.CreateTask(req)
}

func (u *PostgresUsecase) GetTasks(filter models.TaskFilter, sortBy string) ([]*models.Task, error) {
	return u.service.GetTasks(filter, sortBy)
}

func (u *PostgresUsecase) UpdateTask(id int, title, description, priority string, dueDate *time.Time) (*models.Task, error) {
	req := &models.UpdateTaskRequest{
		Title:       title,
		Description: description,
		Priority:    priority,
		DueDate:     dueDate,
	}
	
	return u.service.UpdateTask(id, req)
}

func (u *PostgresUsecase) ToggleTask(id int) (*models.Task, error) {
	return u.service.ToggleTask(id)
}

func (u *PostgresUsecase) DeleteTask(id int) error {
	return u.service.DeleteTask(id)
}

func (u *PostgresUsecase) GetTaskStats() (*models.TaskStats, error) {
	return u.service.GetTaskStats()
}