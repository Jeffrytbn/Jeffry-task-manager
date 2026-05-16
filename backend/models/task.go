package models

import "time"

// TaskStatus defines allowed values for Task.Status
type TaskStatus string

const (
	StatusPending    TaskStatus = "pending"
	StatusInProgress TaskStatus = "in_progress"
	StatusDone       TaskStatus = "done"
)

// Task represents the tasks table in PostgreSQL.
type Task struct {
	ID          uint       `gorm:"primaryKey;autoIncrement"        json:"id"`
	Title       string     `gorm:"type:varchar(255);not null"       json:"title"`
	Description string     `gorm:"type:text"                        json:"description"`
	Status      TaskStatus `gorm:"type:varchar(20);default:'pending'" json:"status"`
	CreatedAt   time.Time  `gorm:"autoCreateTime"                   json:"created_at"`
}

// CreateTaskRequest is the payload for POST /api/tasks
type CreateTaskRequest struct {
	Title       string `json:"title"       binding:"required,min=3,max=255"`
	Description string `json:"description"`
	Status      string `json:"status"      binding:"omitempty,oneof=pending in_progress done"`
}

// UpdateTaskRequest is the payload for PUT /api/tasks/:id
type UpdateTaskRequest struct {
	Title       string `json:"title"       binding:"omitempty,min=3,max=255"`
	Description string `json:"description"`
	Status      string `json:"status"      binding:"omitempty,oneof=pending in_progress done"`
}
