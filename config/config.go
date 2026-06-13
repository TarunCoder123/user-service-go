package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// Config holds all the value configuration for the application
// Values are read from environment variables(or .env in developement)

type Config struct {
	// Server
	Port string
	Env  string

	// Database
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string

	// JWT
	JWTSecret      string
	JWTExpiryHours int
}

// Load reads .env file (if present) then reads environment variables.
// IN production(DOckets/k8s) there is no .env file -> env vars are injected directly
func Load() *Config {
	// godotenv.Load() silently does nothing if .env doesn't exist,
	// so this is safe to call in produciton too.
	godotenv.Load()

	return &Config{
		Port: getEnv("PORT", "8080"),
		Env:  getEnv("ENV", "development"),

		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "5432"),
		DBUser:     getEnv("DB_USER", "postgres"),
		DBPassword: getEnv("DB_PASSWORD", ""),
		DBName:     getEnv("DB_NAME", "myapi"),
		DBSSLMode:  getEnv("DB_SSLMODE", "disable"),

		JWTSecret:      getEnv("JWT_SECRET", "change-me"),
		JWTExpiryHours: getEnvInt("JWT_EXPIRY_HOURS", 24),
	}
}

// DSN builds the PostgresSQL connection string for GORM.
// Format : "host=...User=...password=...dbname=...port=...sslmode=..."
func (c *Config) DSN() string {
	return fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=UTC",
		c.DBHost, c.DBUser, c.DBPassword, c.DBName, c.DBPort, c.DBSSLMode,
	)
}

// Isdevelopment returns true when running locally.
// Used to toggle debuf logging, Gin debug mode,etc.
func (c *Config) IsDevelopment() bool {
	return c.Env == "development"
}

// getEnv reads an env variable, returing fallback if not set.
func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

// getEnvInt reads an env variable as integer, returing fallback if not set or invalid.
func getEnvInt(key string, fallback int) int {
	if value := os.Getenv(key); value != "" {
		if i, err := strconv.Atoi(value); err != nil {
			return i
		}
	}
	return fallback
}
