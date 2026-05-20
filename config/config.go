// config/config.go
package config

import (
    "fmt"
    "os"

    "github.com/joho/godotenv"
)

type AppConfig struct {
    DatabaseURL string
}

func Load() (*AppConfig, error) {
    // Load .env if it exists (ignored in production)
    _ = godotenv.Load()

    dbURL := os.Getenv("DATABASE_URL")
    if dbURL == "" {
        return nil, fmt.Errorf("DATABASE_URL environment variable is required")
    }

    return &AppConfig{DatabaseURL: dbURL}, nil
}