package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/jmoiron/sqlx"
	"todo-app/internal/config"
	"todo-app/internal/database"
	"todo-app/internal/models"
	"todo-app/internal/repository"
	"todo-app/internal/service"
	"todo-app/internal/usecase"
)

// App struct
type App struct {
	ctx        context.Context
	usecase    usecase.TaskUsecase
	db         *sqlx.DB
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	
	// Load configuration
	cfg := config.Load()
	
	// Connect to database
	db, err := database.NewConnection(cfg)
	if err != nil {
		log.Printf("Failed to connect to database: %v", err)
		log.Println("Falling back to JSON file storage...")
		// Fallback to JSON storage if PostgreSQL is not available
		a.usecase = usecase.NewJSONUsecase()
		log.Println("JSON file storage initialized successfully")
		return
	}
	
	// Save database connection
	a.db = db
	
	// Create tables if they don't exist
	if err := database.CreateTables(db); err != nil {
		log.Printf("Failed to create tables: %v", err)
		log.Println("Falling back to JSON file storage...")
		a.usecase = usecase.NewJSONUsecase()
		log.Println("JSON file storage initialized successfully")
		database.CloseConnection(db)
		a.db = nil
		return
	}
	
	// Initialize layers
	repo := repository.NewTaskRepository(db)
	svc := service.NewTaskService(repo)
	a.usecase = usecase.NewTaskUsecase(svc)
	
	log.Println("PostgreSQL connection established successfully")
}

// shutdown is called when the app is shutting down
func (a *App) shutdown(ctx context.Context) {
	if a.db != nil {
		database.CloseConnection(a.db)
		log.Println("Database connection closed")
	}
}

// checkUsecase checks if usecase is available, returns error if not
func (a *App) checkUsecase() error {
	if a.usecase == nil {
		return fmt.Errorf("database not available, please check PostgreSQL connection")
	}
	return nil
}

// AddTask adds a new task to the list
func (a *App) AddTask(title, description, priority string, dueDate *time.Time) (models.Task, error) {
	log.Printf("AddTask called with: title=%s, description=%s, priority=%s, dueDate=%v", title, description, priority, dueDate)
	
	if err := a.checkUsecase(); err != nil {
		log.Printf("checkUsecase failed: %v", err)
		return models.Task{}, err
	}
	
	task, err := a.usecase.AddTask(title, description, priority, dueDate)
	if err != nil {
		log.Printf("usecase.AddTask failed: %v", err)
		return models.Task{}, err
	}
	
	log.Printf("Task created successfully: %+v", *task)
	return *task, nil
}

// GetTasks returns all tasks with optional filtering and sorting
func (a *App) GetTasks(filter models.TaskFilter, sortBy string) ([]models.Task, error) {
	if err := a.checkUsecase(); err != nil {
		return nil, err
	}
	
	tasks, err := a.usecase.GetTasks(filter, sortBy)
	if err != nil {
		return nil, err
	}
	
	// Convert []*models.Task to []models.Task
	result := make([]models.Task, len(tasks))
	for i, task := range tasks {
		result[i] = *task
	}
	
	return result, nil
}

// UpdateTask updates an existing task
func (a *App) UpdateTask(id int, title, description, priority string, dueDate *time.Time) (models.Task, error) {
	if err := a.checkUsecase(); err != nil {
		return models.Task{}, err
	}
	
	task, err := a.usecase.UpdateTask(id, title, description, priority, dueDate)
	if err != nil {
		return models.Task{}, err
	}
	
	return *task, nil
}

// ToggleTask toggles the completion status of a task
func (a *App) ToggleTask(id int) (models.Task, error) {
	if err := a.checkUsecase(); err != nil {
		return models.Task{}, err
	}
	
	task, err := a.usecase.ToggleTask(id)
	if err != nil {
		return models.Task{}, err
	}
	
	return *task, nil
}

// DeleteTask deletes a task by ID
func (a *App) DeleteTask(id int) error {
	if err := a.checkUsecase(); err != nil {
		return err
	}
	
	return a.usecase.DeleteTask(id)
}

// GetTaskStats returns statistics about tasks
func (a *App) GetTaskStats() (map[string]int, error) {
	if err := a.checkUsecase(); err != nil {
		return nil, err
	}
	
	stats, err := a.usecase.GetTaskStats()
	if err != nil {
		return nil, err
	}
	
	return map[string]int{
		"total":     stats.Total,
		"active":    stats.Active,
		"completed": stats.Completed,
	}, nil
}
