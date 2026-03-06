package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	// Server
	Port string
	Env  string

	// Database
	DatabaseURL string

	// Redis
	RedisAddr     string
	RedisPassword string
	RedisDB       int

	// Auth
	JWTSecret          string
	JWTExpiryHours     int
	PINHashCost        int
	LoginMaxAttempts   int // failed attempts before account lockout

	// Africa's Talking (SMS)
	ATAPIKey   string
	ATUsername string
	ATSenderID string

	// SendGrid (Email) — legacy; kept for backwards compatibility
	SendGridAPIKey string
	EmailFromAddr  string
	EmailFromName  string

	// Resend.com (Email — Module 2.7)
	ResendAPIKey string

	// Azure Blob Storage
	AzureStorageAccount string
	AzureStorageKey     string
	AzureStorageContainer string
}

func Load() (*Config, error) {
	// Load .env in development; no-op if file doesn't exist in production
	_ = godotenv.Load()

	cfg := &Config{
		Port:            getEnv("PORT", "8080"),
		Env:             getEnv("ENV", "development"),
		DatabaseURL:     mustEnv("DATABASE_URL"),
		RedisAddr:       getEnv("REDIS_ADDR", "localhost:6379"),
		RedisPassword:   getEnv("REDIS_PASSWORD", ""),
		RedisDB:         getEnvInt("REDIS_DB", 0),
		JWTSecret:        mustEnv("JWT_SECRET"),
		JWTExpiryHours:   getEnvInt("JWT_EXPIRY_HOURS", 12),
		PINHashCost:      getEnvInt("PIN_HASH_COST", 12),
		LoginMaxAttempts: getEnvInt("LOGIN_MAX_ATTEMPTS", 5),
		ATAPIKey:        getEnv("AT_API_KEY", ""),
		ATUsername:      getEnv("AT_USERNAME", "sandbox"),
		ATSenderID:      getEnv("AT_SENDER_ID", ""),
		SendGridAPIKey:  getEnv("SENDGRID_API_KEY", ""),
		EmailFromAddr:   getEnv("EMAIL_FROM_ADDR", ""),
		EmailFromName:   getEnv("EMAIL_FROM_NAME", "Fuel ERP"),
		ResendAPIKey:    getEnv("RESEND_API_KEY", ""),
		AzureStorageAccount:   getEnv("AZURE_STORAGE_ACCOUNT", ""),
		AzureStorageKey:       getEnv("AZURE_STORAGE_KEY", ""),
		AzureStorageContainer: getEnv("AZURE_STORAGE_CONTAINER", "fuel-erp"),
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func mustEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		panic("required environment variable not set: " + key)
	}
	return v
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return fallback
}
