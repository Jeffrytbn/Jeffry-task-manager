package repositories

import (
	"task-manager-backend/models"

	"gorm.io/gorm"
)

// TaskRepository defines the data access contract for Task operations.
type TaskRepository interface {
	GetAll() ([]models.Task, error)
	GetByID(id uint) (*models.Task, error)
	Create(task *models.Task) error
	Update(task *models.Task) error
	Delete(id uint) error
}

// taskRepository is the PostgreSQL implementation of TaskRepository.
type taskRepository struct {
	db *gorm.DB
}

// NewTaskRepository creates a new instance of taskRepository.
func NewTaskRepository(db *gorm.DB) TaskRepository {
	return &taskRepository{db: db}
}

// GetAll retrieves all tasks ordered by newest first.
func (r *taskRepository) GetAll() ([]models.Task, error) {
	var tasks []models.Task
	result := r.db.Order("created_at DESC").Find(&tasks)
	return tasks, result.Error
}

// GetByID fetches a single task by its primary key.
func (r *taskRepository) GetByID(id uint) (*models.Task, error) {
	var task models.Task
	result := r.db.First(&task, id)
	if result.Error != nil {
		return nil, result.Error
	}
	return &task, nil
}

// Create inserts a new task record into the database.
func (r *taskRepository) Create(task *models.Task) error {
	return r.db.Create(task).Error
}

// Update saves all changes to an existing task record.
func (r *taskRepository) Update(task *models.Task) error {
	return r.db.Save(task).Error
}

// Delete removes a task record by its ID (hard delete).
func (r *taskRepository) Delete(id uint) error {
	result := r.db.Delete(&models.Task{}, id)
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return result.Error
}
