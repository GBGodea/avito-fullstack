package service_test

import (
	"context"
	"testing"
	"time"

	"ai-assistant-catalog/backend/internal/domain"
	"ai-assistant-catalog/backend/internal/repository/memory"
	"ai-assistant-catalog/backend/internal/service"
)

func TestCreateAssistantRequiresExistingCategory(t *testing.T) {
	store := memory.New()
	auth := service.NewAuthService(store, "secret", time.Hour)
	assistants := service.NewAssistantService(store, store)
	_, admin, err := auth.DummyLogin(context.Background(), domain.RoleAdmin)
	if err != nil {
		t.Fatal(err)
	}

	_, err = assistants.Create(context.Background(), service.Claims{UserID: admin.ID, Role: admin.Role}, service.AssistantInput{
		Name: "Broken", Description: "Broken", CategoryID: "missing", Model: "gpt-4o-mini", SystemPrompt: "Prompt",
	})
	if err == nil {
		t.Fatal("expected validation error")
	}
	if domain.KindOf(err) != domain.KindValidation {
		t.Fatalf("kind = %s, want validation", domain.KindOf(err))
	}
}
