package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	Addr               string
	DatabaseURL        string
	MigrationsDir      string
	JWTSecret          string
	TokenTTL           time.Duration
	CORSAllowedOrigins string
	LLMProvider        string
	LLMTimeout         time.Duration
	OpenAIBaseURL      string
	OpenAIAPIKey       string
}

func Load() Config {
	return Config{
		Addr:               env("SERVER_ADDR", ":8080"),
		DatabaseURL:        env("DATABASE_URL", "postgres://app:app@localhost:5432/assistants?sslmode=disable"),
		MigrationsDir:      env("MIGRATIONS_DIR", "migrations"),
		JWTSecret:          env("JWT_SECRET", "dev-secret-change-me"),
		TokenTTL:           envDuration("TOKEN_TTL", 24*time.Hour),
		CORSAllowedOrigins: env("CORS_ALLOWED_ORIGINS", "http://localhost:3000"),
		LLMProvider:        env("LLM_PROVIDER", "mock"),
		LLMTimeout:         envDuration("LLM_TIMEOUT", 5*time.Second),
		OpenAIBaseURL:      env("OPENAI_BASE_URL", "https://api.openai.com/v1"),
		OpenAIAPIKey:       env("OPENAI_API_KEY", ""),
	}
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func envDuration(key string, fallback time.Duration) time.Duration {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	if parsed, err := time.ParseDuration(value); err == nil {
		return parsed
	}
	if seconds, err := strconv.Atoi(value); err == nil {
		return time.Duration(seconds) * time.Second
	}
	return fallback
}
