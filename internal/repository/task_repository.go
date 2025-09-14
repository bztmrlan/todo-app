package repository

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"
	"todo-app/internal/models"
)

type TaskRepository interface {
	Create(task *models.CreateTaskRequest) (*models.Task, error)
	GetByID(id int) (*models.Task, error)
	GetAll(filter models.TaskFilter, sortBy string) ([]*models.Task, error)
	Update(id int, task *models.UpdateTaskRequest) (*models.Task, error)
	Delete(id int) error
	ToggleComplete(id int) (*models.Task, error)
	GetStats() (*models.TaskStats, error)
}

type taskRepository struct {
	db *sqlx.DB
}

func NewTaskRepository(db *sqlx.DB) TaskRepository {
	return &taskRepository{db: db}
}

func (r *taskRepository) Create(req *models.CreateTaskRequest) (*models.Task, error) {
	query := `
		INSERT INTO tasks (title, description, priority, due_date, completed, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, title, description, priority, due_date, completed, created_at, updated_at
	`
	
	now := time.Now()
	task := &models.Task{
		Title:       req.Title,
		Description: req.Description,
		Priority:    req.Priority,
		DueDate:     req.DueDate,
		Completed:   false,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	
	err := r.db.QueryRowx(query, 
		task.Title, 
		task.Description, 
		task.Priority, 
		task.DueDate, 
		task.Completed, 
		task.CreatedAt, 
		task.UpdatedAt,
	).StructScan(task)
	
	if err != nil {
		return nil, fmt.Errorf("failed to create task: %w", err)
	}
	
	return task, nil
}

func (r *taskRepository) GetByID(id int) (*models.Task, error) {
	query := `
		SELECT id, title, description, priority, due_date, completed, created_at, updated_at
		FROM tasks WHERE id = $1
	`
	
	task := &models.Task{}
	err := r.db.Get(task, query, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("task with ID %d not found", id)
		}
		return nil, fmt.Errorf("failed to get task: %w", err)
	}
	
	return task, nil
}

func (r *taskRepository) GetAll(filter models.TaskFilter, sortBy string) ([]*models.Task, error) {
	query := "SELECT id, title, description, priority, due_date, completed, created_at, updated_at FROM tasks"
	whereClause := r.buildWhereClause(filter)
	orderClause := r.buildOrderClause(sortBy)
	
	fullQuery := query + whereClause + orderClause
	
	rows, err := r.db.Query(fullQuery)
	if err != nil {
		return nil, fmt.Errorf("failed to get tasks: %w", err)
	}
	defer rows.Close()
	
	var tasks []*models.Task
	for rows.Next() {
		task := &models.Task{}
		err := rows.Scan(
			&task.ID,
			&task.Title,
			&task.Description,
			&task.Priority,
			&task.DueDate,
			&task.Completed,
			&task.CreatedAt,
			&task.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan task: %w", err)
		}
		tasks = append(tasks, task)
	}
	
	return tasks, nil
}

func (r *taskRepository) Update(id int, req *models.UpdateTaskRequest) (*models.Task, error) {
	query := `
		UPDATE tasks 
		SET title = $1, description = $2, priority = $3, due_date = $4, updated_at = $5
		WHERE id = $6
		RETURNING id, title, description, priority, due_date, completed, created_at, updated_at
	`
	
	task := &models.Task{}
	err := r.db.QueryRowx(query, 
		req.Title, 
		req.Description, 
		req.Priority, 
		req.DueDate, 
		time.Now(), 
		id,
	).StructScan(task)
	
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("task with ID %d not found", id)
		}
		return nil, fmt.Errorf("failed to update task: %w", err)
	}
	
	return task, nil
}

func (r *taskRepository) Delete(id int) error {
	query := "DELETE FROM tasks WHERE id = $1"
	result, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete task: %w", err)
	}
	
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	
	if rowsAffected == 0 {
		return fmt.Errorf("task with ID %d not found", id)
	}
	
	return nil
}

func (r *taskRepository) ToggleComplete(id int) (*models.Task, error) {
	query := `
		UPDATE tasks 
		SET completed = NOT completed, updated_at = $1
		WHERE id = $2
		RETURNING id, title, description, priority, due_date, completed, created_at, updated_at
	`
	
	task := &models.Task{}
	err := r.db.QueryRowx(query, time.Now(), id).StructScan(task)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("task with ID %d not found", id)
		}
		return nil, fmt.Errorf("failed to toggle task: %w", err)
	}
	
	return task, nil
}

func (r *taskRepository) GetStats() (*models.TaskStats, error) {
	query := `
		SELECT 
			COUNT(*) as total,
			COUNT(CASE WHEN completed = false THEN 1 END) as active,
			COUNT(CASE WHEN completed = true THEN 1 END) as completed
		FROM tasks
	`
	
	stats := &models.TaskStats{}
	err := r.db.Get(stats, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get stats: %w", err)
	}
	
	return stats, nil
}

func (r *taskRepository) buildWhereClause(filter models.TaskFilter) string {
	conditions := []string{}
	
	if filter.Status != "all" {
		if filter.Status == "active" {
			conditions = append(conditions, "completed = false")
		} else if filter.Status == "completed" {
			conditions = append(conditions, "completed = true")
		}
	}
	
	if filter.Priority != "all" {
		conditions = append(conditions, fmt.Sprintf("priority = '%s'", filter.Priority))
	}
	
	if filter.Date != "all" {
		switch filter.Date {
		case "today":
			conditions = append(conditions, "DATE(due_date) = CURRENT_DATE")
		case "week":
			conditions = append(conditions, "due_date >= CURRENT_DATE AND due_date <= CURRENT_DATE + INTERVAL '7 days'")
		case "overdue":
			conditions = append(conditions, "due_date < CURRENT_DATE AND completed = false")
		}
	}
	
	if len(conditions) == 0 {
		return ""
	}
	
	return " WHERE " + conditions[0]
}

func (r *taskRepository) buildOrderClause(sortBy string) string {
	switch sortBy {
	case "priority":
		return " ORDER BY CASE priority WHEN 'high' THEN 1 WHEN 'medium' THEN 2 WHEN 'low' THEN 3 END, created_at DESC"
	case "dueDate":
		return " ORDER BY due_date ASC NULLS LAST, created_at DESC"
	case "createdAt":
		return " ORDER BY created_at DESC"
	default:
		return " ORDER BY created_at DESC"
	}
}