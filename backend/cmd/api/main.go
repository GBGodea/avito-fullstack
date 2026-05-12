package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"ai-assistant-catalog/backend/internal/config"
	"ai-assistant-catalog/backend/internal/httpapi"
	"ai-assistant-catalog/backend/internal/llm"
	"ai-assistant-catalog/backend/internal/repository/postgres"
	"ai-assistant-catalog/backend/internal/service"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	cfg := config.Load()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	store, err := postgres.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("open database", "error", err)
		os.Exit(1)
	}
	defer store.Close()

	if err := store.Migrate(ctx, cfg.MigrationsDir); err != nil {
		logger.Error("run migrations", "error", err)
		os.Exit(1)
	}

	authSvc := service.NewAuthService(store, cfg.JWTSecret, cfg.TokenTTL)
	categorySvc := service.NewCategoryService(store)
	assistantSvc := service.NewAssistantService(store, store)
	runSvc := service.NewRunService(store, store, provider(cfg), cfg.LLMTimeout)

	server := &http.Server{
		Addr:              cfg.Addr,
		Handler:           httpapi.NewServer(authSvc, categorySvc, assistantSvc, runSvc, cfg.CORSAllowedOrigins, logger).Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		logger.Info("backend listening", "addr", cfg.Addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("listen and serve", "error", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("shutdown", "error", err)
	}
}

func provider(cfg config.Config) llm.Provider {
	if strings.EqualFold(cfg.LLMProvider, "openai") {
		return llm.NewOpenAIProvider(cfg.OpenAIBaseURL, cfg.OpenAIAPIKey, &http.Client{Timeout: cfg.LLMTimeout})
	}
	return llm.NewMockProvider()
}
