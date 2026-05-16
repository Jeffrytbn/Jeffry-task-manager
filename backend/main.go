package main

import (
	"log"
	"os"

	"task-manager-backend/config"
	"task-manager-backend/routes"

	"github.com/joho/godotenv"
)

func main() {
	// ── Load .env file (dev only — ignored if vars already set by OS/Docker) ──
	if err := godotenv.Load(); err != nil {
		log.Println("[MAIN] No .env file found, reading from environment directly")
	}

	// ── Connect to PostgreSQL & run AutoMigrate ────────────────────────────────
	config.ConnectDatabase()

	// ── Setup Gin router with all routes & middleware ─────────────────────────
	r := routes.SetupRouter(config.DB)

	// ── Start server ──────────────────────────────────────────────────────────
	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("[MAIN] Task Manager API starting on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("[MAIN] Failed to start server: %v", err)
	}
}
