package config

import (
	"fmt"
	"log"
	"os"

	"task-manager-backend/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// DB is the global GORM database instance.
var DB *gorm.DB

// ConnectDatabase initializes the PostgreSQL connection using environment variables
// and runs AutoMigrate for all registered models.
func ConnectDatabase() {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s TimeZone=%s",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
		getEnvOrDefault("DB_SSLMODE", "disable"),
		getEnvOrDefault("DB_TIMEZONE", "Asia/Jakarta"),
	)

	gormConfig := &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	}

	db, err := gorm.Open(postgres.Open(dsn), gormConfig)
	if err != nil {
		log.Fatalf("[DATABASE] Failed to connect to PostgreSQL: %v", err)
	}

	// AutoMigrate — creates/updates tables to match models
	if err := db.AutoMigrate(&models.Task{}); err != nil {
		log.Fatalf("[DATABASE] AutoMigrate failed: %v", err)
	}

	log.Println("[DATABASE] PostgreSQL connected & migrated successfully")
	DB = db
}

// getEnvOrDefault returns the env variable value or a fallback default.
func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
