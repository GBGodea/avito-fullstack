package config

import (
	"testing"
	"time"
)

func TestLoadUsesDefaultsAndEnvOverrides(t *testing.T) {
	t.Setenv("SERVER_ADDR", ":9090")
	t.Setenv("DATABASE_URL", "postgres://custom")
	t.Setenv("TOKEN_TTL", "2h")
	t.Setenv("LLM_TIMEOUT", "7")
	t.Setenv("LLM_PROVIDER", "openai")

	cfg := Load()

	if cfg.Addr != ":9090" {
		t.Fatalf("addr = %s", cfg.Addr)
	}
	if cfg.DatabaseURL != "postgres://custom" {
		t.Fatalf("database url = %s", cfg.DatabaseURL)
	}
	if cfg.TokenTTL != 2*time.Hour {
		t.Fatalf("token ttl = %s", cfg.TokenTTL)
	}
	if cfg.LLMTimeout != 7*time.Second {
		t.Fatalf("llm timeout = %s", cfg.LLMTimeout)
	}
	if cfg.LLMProvider != "openai" {
		t.Fatalf("provider = %s", cfg.LLMProvider)
	}
}

func TestLoadFallsBackOnInvalidDurations(t *testing.T) {
	t.Setenv("TOKEN_TTL", "invalid")
	t.Setenv("LLM_TIMEOUT", "invalid")

	cfg := Load()

	if cfg.TokenTTL != 24*time.Hour {
		t.Fatalf("token ttl = %s", cfg.TokenTTL)
	}
	if cfg.LLMTimeout != 5*time.Second {
		t.Fatalf("llm timeout = %s", cfg.LLMTimeout)
	}
}
