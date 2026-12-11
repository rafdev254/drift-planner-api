package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Port        string
	DBDSN       string
	AppTimezone string
	CORSOrigins []string
}

func Load() (*Config, error) {
	// Load .env if present; ignore error if file does not exist.
	_ = godotenv.Load()

	port := getEnv("PORT", "8080")
	dbDSN := getEnv("DB_DSN", "postgres://postgres:postgres@localhost:5432/routine_planner?sslmode=disable")
	if strings.TrimSpace(dbDSN) == "" {
		return nil, fmt.Errorf("DB_DSN must not be empty")
	}

	appTimezone := getEnv("APP_TIMEZONE", "Asia/Jakarta")
	rawOrigins := getEnv("CORS_ORIGIN", "http://localhost:3000")

	var origins []string
	for _, origin := range strings.Split(rawOrigins, ",") {
		trimmed := strings.TrimSpace(origin)
		if trimmed != "" {
			origins = append(origins, trimmed)
		}
	}
	if len(origins) == 0 {
		origins = []string{"http://localhost:3000"}
	}

	return &Config{
		Port:        port,
		DBDSN:       dbDSN,
		AppTimezone: appTimezone,
		CORSOrigins: origins,
	}, nil
}

func getEnv(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok && strings.TrimSpace(val) != "" {
		return val
	}
	return fallback
}
