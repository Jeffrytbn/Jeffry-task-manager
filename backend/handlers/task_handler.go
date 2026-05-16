package handlers

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"task-manager-backend/models"
	"task-manager-backend/repositories"
	"task-manager-backend/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// TaskHandler holds the repository dependency.
type TaskHandler struct {
	repo repositories.TaskRepository
}

// NewTaskHandler creates a TaskHandler with the given repository.
func NewTaskHandler(repo repositories.TaskRepository) *TaskHandler {
	return &TaskHandler{repo: repo}
}

// ── GET /api/tasks ────────────────────────────────────────────────────────────

// GetAllTasks returns all tasks ordered by newest first.
func (h *TaskHandler) GetAllTasks(c *gin.Context) {
	tasks, err := h.repo.GetAll()
	if err != nil {
		log.Printf("[HANDLER] GetAllTasks error: %v", err)
		utils.RespondError(c, http.StatusInternalServerError, "Failed to retrieve tasks", err.Error())
		return
	}

	utils.RespondSuccess(c, http.StatusOK, "Tasks retrieved successfully", tasks)
}

// ── GET /api/tasks/:id ────────────────────────────────────────────────────────

// GetTaskByID returns a single task by its numeric ID.
func (h *TaskHandler) GetTaskByID(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		return // parseID already wrote the response
	}

	task, err := h.repo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			utils.RespondError(c, http.StatusNotFound, "Task not found", nil)
			return
		}
		log.Printf("[HANDLER] GetTaskByID error: %v", err)
		utils.RespondError(c, http.StatusInternalServerError, "Failed to retrieve task", err.Error())
		return
	}

	utils.RespondSuccess(c, http.StatusOK, "Task retrieved successfully", task)
}

// ── POST /api/tasks ───────────────────────────────────────────────────────────

// CreateTask creates a new task from the JSON body.
func (h *TaskHandler) CreateTask(c *gin.Context) {
	var req models.CreateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.RespondValidationError(c, http.StatusBadRequest, err)
		return
	}

	task := &models.Task{
		Title:       req.Title,
		Description: req.Description,
		Status:      models.StatusPending, // default status
	}

	// Override status if explicitly provided
	if req.Status != "" {
		task.Status = models.TaskStatus(req.Status)
	}

	if err := h.repo.Create(task); err != nil {
		log.Printf("[HANDLER] CreateTask error: %v", err)
		utils.RespondError(c, http.StatusInternalServerError, "Failed to create task", err.Error())
		return
	}

	utils.RespondSuccess(c, http.StatusCreated, "Task created successfully", task)
}

// ── PUT /api/tasks/:id ────────────────────────────────────────────────────────

// UpdateTask updates title, description, or status of an existing task.
func (h *TaskHandler) UpdateTask(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		return
	}

	// Ensure the task exists first
	task, err := h.repo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			utils.RespondError(c, http.StatusNotFound, "Task not found", nil)
			return
		}
		log.Printf("[HANDLER] UpdateTask fetch error: %v", err)
		utils.RespondError(c, http.StatusInternalServerError, "Failed to fetch task", err.Error())
		return
	}

	var req models.UpdateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.RespondValidationError(c, http.StatusBadRequest, err)
		return
	}

	// Apply partial updates — only override non-zero fields
	if req.Title != "" {
		task.Title = req.Title
	}
	if req.Description != "" {
		task.Description = req.Description
	}
	if req.Status != "" {
		task.Status = models.TaskStatus(req.Status)
	}

	if err := h.repo.Update(task); err != nil {
		log.Printf("[HANDLER] UpdateTask error: %v", err)
		utils.RespondError(c, http.StatusInternalServerError, "Failed to update task", err.Error())
		return
	}

	utils.RespondSuccess(c, http.StatusOK, "Task updated successfully", task)
}

// ── DELETE /api/tasks/:id ─────────────────────────────────────────────────────

// DeleteTask removes a task by ID.
func (h *TaskHandler) DeleteTask(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		return
	}

	if err := h.repo.Delete(id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			utils.RespondError(c, http.StatusNotFound, "Task not found", nil)
			return
		}
		log.Printf("[HANDLER] DeleteTask error: %v", err)
		utils.RespondError(c, http.StatusInternalServerError, "Failed to delete task", err.Error())
		return
	}

	utils.RespondSuccess(c, http.StatusOK, "Task deleted successfully", nil)
}

// ── helper ────────────────────────────────────────────────────────────────────

// parseID extracts and validates the :id route parameter.
// Returns 400 Bad Request if the ID is not a valid positive integer.
func parseID(c *gin.Context) (uint, error) {
	idStr := c.Param("id")
	idInt, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil || idInt == 0 {
		utils.RespondError(c, http.StatusBadRequest, "Invalid task ID", "ID must be a positive integer")
		return 0, errors.New("invalid id")
	}
	return uint(idInt), nil
}
