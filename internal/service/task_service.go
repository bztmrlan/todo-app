package service

import (
	"fmt"

	"todo-app/internal/models"
	"todo-app/internal/repository"
)

type TaskService interface {
	CreateTask(req *models.CreateTaskRequest) (*models.Task, error)
	GetTask(id int) (*models.Task, error)
	GetTasks(filter models.TaskFilter, sortBy string) ([]*models.Task, error)
	UpdateTask(id int, req *models.UpdateTaskRequest) (*models.Task, error)
	DeleteTask(id int) error
	ToggleTask(id int) (*models.Task, error)
	GetTaskStats() (*models.TaskStats, error)
}

type taskService struct {
	repo repository.TaskRepository
}

func NewTaskService(repo repository.TaskRepository) TaskService {
	return &taskService{repo: repo}
}

func (s *taskService) CreateTask(req *models.CreateTaskRequest) (*models.Task, error) {
	// Validation
	if req.Title == "" {
		return nil, fmt.Errorf("task title cannot be empty")
	}
	
	if req.Priority == "" {
		req.Priority = "medium"
	}
	
	// Validate priority
	validPriorities := map[string]bool{"low": true, "medium": true, "high": true}
	if !validPriorities[req.Priority] {
		req.Priority = "medium"
	}
	
	return s.repo.Create(req)
}

func (s *taskService) GetTask(id int) (*models.Task, error) {
	if id <= 0 {
		return nil, fmt.Errorf("invalid task ID")
	}
	
	return s.repo.GetByID(id)
}

func (s *taskService) GetTasks(filter models.TaskFilter, sortBy string) ([]*models.Task, error) {
	// Validate filter
	if filter.Status != "all" && filter.Status != "active" && filter.Status != "completed" {
		filter.Status = "all"
	}
	
	if filter.Priority != "all" && filter.Priority != "low" && filter.Priority != "medium" && filter.Priority != "high" {
		filter.Priority = "all"
	}
	
	if filter.Date != "all" && filter.Date != "today" && filter.Date != "week" && filter.Date != "overdue" {
		filter.Date = "all"
	}
	
	// Validate sortBy
	validSortOptions := map[string]bool{"createdAt": true, "priority": true, "dueDate": true}
	if !validSortOptions[sortBy] {
		sortBy = "createdAt"
	}
	
	return s.repo.GetAll(filter, sortBy)
}

func (s *taskService) UpdateTask(id int, req *models.UpdateTaskRequest) (*models.Task, error) {
	if id <= 0 {
		return nil, fmt.Errorf("invalid task ID")
	}
	
	if req.Title == "" {
		return nil, fmt.Errorf("task title cannot be empty")
	}
	
	// Validate priority
	validPriorities := map[string]bool{"low": true, "medium": true, "high": true}
	if req.Priority != "" && !validPriorities[req.Priority] {
		req.Priority = "medium"
	}
	
	return s.repo.Update(id, req)
}

func (s *taskService) DeleteTask(id int) error {
	if id <= 0 {
		return fmt.Errorf("invalid task ID")
	}
	
	return s.repo.Delete(id)
}

func (s *taskService) ToggleTask(id int) (*models.Task, error) {
	if id <= 0 {
		return nil, fmt.Errorf("invalid task ID")
	}
	
	return s.repo.ToggleComplete(id)
}

func (s *taskService) GetTaskStats() (*models.TaskStats, error) {
	return s.repo.GetStats()
}