package routes

import (
	"task-manager-backend/handlers"
	"task-manager-backend/middleware"
	"task-manager-backend/repositories"
	"task-manager-backend/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// SetupRouter wires together all middleware and routes, and returns the Gin engine.
func SetupRouter(db *gorm.DB) *gin.Engine {
	r := gin.Default()

	// ── Global Middleware ──────────────────────────────────────────────────────
	r.Use(middleware.CORSMiddleware())

	// ── Health check ──────────────────────────────────────────────────────────
	r.GET("/health", func(c *gin.Context) {
		utils.RespondSuccess(c, 200, "Service is running", gin.H{
			"status":  "ok",
			"service": "task-manager-api",
		})
	})

	// ── Dependency injection ───────────────────────────────────────────────────
	taskRepo := repositories.NewTaskRepository(db)
	taskHandler := handlers.NewTaskHandler(taskRepo)

	// ── API routes ────────────────────────────────────────────────────────────
	api := r.Group("/api")
	{
		tasks := api.Group("/tasks")
		{
			tasks.GET("", taskHandler.GetAllTasks)
			tasks.GET("/:id", taskHandler.GetTaskByID)
			tasks.POST("", taskHandler.CreateTask)
			tasks.PUT("/:id", taskHandler.UpdateTask)
			tasks.DELETE("/:id", taskHandler.DeleteTask)
		}
	}

	// ── 404 handler ───────────────────────────────────────────────────────────
	r.NoRoute(func(c *gin.Context) {
		utils.RespondError(c, 404, "Route not found", nil)
	})

	return r
}
