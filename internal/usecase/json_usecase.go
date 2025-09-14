package usecase

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	"todo-app/internal/models"
)

// JSONUsecase implements TaskUsecase using JSON file storage
type JSONUsecase struct {
	tasks    []models.Task
	nextID   int
	dataFile string
}

// NewJSONUsecase creates a new JSON-based usecase
func NewJSONUsecase() TaskUsecase {
	usecase := &JSONUsecase{
		tasks:    make([]models.Task, 0),
		nextID:   1,
		dataFile: "tasks.json",
	}
	usecase.loadTasks()
	return usecase
}

func (u *JSONUsecase) loadTasks() error {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	
	dataPath := filepath.Join(homeDir, ".todo-app", u.dataFile)
	
	// Create directory if it doesn't exist
	dir := filepath.Dir(dataPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	
	data, err := os.ReadFile(dataPath)
	if err != nil {
		if os.IsNotExist(err) {
			// File doesn't exist, start with empty tasks
			return nil
		}
		return err
	}
	
	var tasks []models.Task
	if err := json.Unmarshal(data, &tasks); err != nil {
		return err
	}
	
	u.tasks = tasks
	if len(tasks) > 0 {
		// Find the highest ID and set nextID
		maxID := 0
		for _, task := range tasks {
			if task.ID > maxID {
				maxID = task.ID
			}
		}
		u.nextID = maxID + 1
	}
	
	return nil
}

func (u *JSONUsecase) saveTasks() error {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	
	dataPath := filepath.Join(homeDir, ".todo-app", u.dataFile)
	
	data, err := json.MarshalIndent(u.tasks, "", "  ")
	if err != nil {
		return err
	}
	
	return os.WriteFile(dataPath, data, 0644)
}

func (u *JSONUsecase) AddTask(title, description, priority string, dueDate *time.Time) (*models.Task, error) {
	if title == "" {
		return nil, fmt.Errorf("task title cannot be empty")
	}
	
	if priority == "" {
		priority = "medium"
	}
	
	now := time.Now()
	task := models.Task{
		ID:          u.nextID,
		Title:       title,
		Description: description,
		Completed:   false,
		Priority:    priority,
		DueDate:     dueDate,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	
	u.tasks = append(u.tasks, task)
	u.nextID++
	
	if err := u.saveTasks(); err != nil {
		return nil, err
	}
	
	return &task, nil
}

func (u *JSONUsecase) GetTasks(filter models.TaskFilter, sortBy string) ([]*models.Task, error) {
	tasks := make([]models.Task, len(u.tasks))
	copy(tasks, u.tasks)
	
	// Apply filters
	tasks = u.filterTasks(tasks, filter)
	
	// Apply sorting
	tasks = u.sortTasks(tasks, sortBy)
	
	// Convert to pointers
	result := make([]*models.Task, len(tasks))
	for i := range tasks {
		result[i] = &tasks[i]
	}
	
	return result, nil
}

func (u *JSONUsecase) UpdateTask(id int, title, description, priority string, dueDate *time.Time) (*models.Task, error) {
	for i, task := range u.tasks {
		if task.ID == id {
			u.tasks[i].Title = title
			u.tasks[i].Description = description
			u.tasks[i].Priority = priority
			u.tasks[i].DueDate = dueDate
			u.tasks[i].UpdatedAt = time.Now()
			
			if err := u.saveTasks(); err != nil {
				return nil, err
			}
			
			return &u.tasks[i], nil
		}
	}
	
	return nil, fmt.Errorf("task with ID %d not found", id)
}

func (u *JSONUsecase) ToggleTask(id int) (*models.Task, error) {
	for i, task := range u.tasks {
		if task.ID == id {
			u.tasks[i].Completed = !u.tasks[i].Completed
			u.tasks[i].UpdatedAt = time.Now()
			
			if err := u.saveTasks(); err != nil {
				return nil, err
			}
			
			return &u.tasks[i], nil
		}
	}
	
	return nil, fmt.Errorf("task with ID %d not found", id)
}

func (u *JSONUsecase) DeleteTask(id int) error {
	for i, task := range u.tasks {
		if task.ID == id {
			u.tasks = append(u.tasks[:i], u.tasks[i+1:]...)
			return u.saveTasks()
		}
	}
	
	return fmt.Errorf("task with ID %d not found", id)
}

func (u *JSONUsecase) GetTaskStats() (*models.TaskStats, error) {
	stats := &models.TaskStats{
		Total:     len(u.tasks),
		Active:    0,
		Completed: 0,
	}
	
	for _, task := range u.tasks {
		if task.Completed {
			stats.Completed++
		} else {
			stats.Active++
		}
	}
	
	return stats, nil
}

func (u *JSONUsecase) filterTasks(tasks []models.Task, filter models.TaskFilter) []models.Task {
	var filtered []models.Task
	
	for _, task := range tasks {
		// Status filter
		if filter.Status != "all" {
			if filter.Status == "active" && task.Completed {
				continue
			}
			if filter.Status == "completed" && !task.Completed {
				continue
			}
		}
		
		// Priority filter
		if filter.Priority != "all" && task.Priority != filter.Priority {
			continue
		}
		
		// Date filter
		if filter.Date != "all" {
			now := time.Now()
			today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
			weekFromNow := today.AddDate(0, 0, 7)
			
			if task.DueDate == nil {
				if filter.Date != "overdue" {
					continue
				}
			} else {
				dueDate := *task.DueDate
				switch filter.Date {
				case "today":
					if !dueDate.After(today) && !dueDate.Before(today) {
						continue
					}
				case "week":
					if dueDate.Before(today) || dueDate.After(weekFromNow) {
						continue
					}
				case "overdue":
					if !dueDate.Before(today) || task.Completed {
						continue
					}
				}
			}
		}
		
		filtered = append(filtered, task)
	}
	
	return filtered
}

func (u *JSONUsecase) sortTasks(tasks []models.Task, sortBy string) []models.Task {
	switch sortBy {
	case "priority":
		sort.Slice(tasks, func(i, j int) bool {
			priorityOrder := map[string]int{"high": 3, "medium": 2, "low": 1}
			return priorityOrder[tasks[i].Priority] > priorityOrder[tasks[j].Priority]
		})
	case "dueDate":
		sort.Slice(tasks, func(i, j int) bool {
			if tasks[i].DueDate == nil && tasks[j].DueDate == nil {
				return tasks[i].CreatedAt.Before(tasks[j].CreatedAt)
			}
			if tasks[i].DueDate == nil {
				return false
			}
			if tasks[j].DueDate == nil {
				return true
			}
			return tasks[i].DueDate.Before(*tasks[j].DueDate)
		})
	case "createdAt":
		sort.Slice(tasks, func(i, j int) bool {
			return tasks[i].CreatedAt.After(tasks[j].CreatedAt)
		})
	default:
		// Default sorting by creation date (newest first)
		sort.Slice(tasks, func(i, j int) bool {
			return tasks[i].CreatedAt.After(tasks[j].CreatedAt)
		})
	}
	
	return tasks
}