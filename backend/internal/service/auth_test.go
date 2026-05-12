package service_test

import (
	"context"
	"testing"
	"time"

	"ai-assistant-catalog/backend/internal/domain"
	"ai-assistant-catalog/backend/internal/repository/memory"
	"ai-assistant-catalog/backend/internal/service"
)

func TestDummyLoginUsesStableIDs(t *testing.T) {
	store := memory.New()
	auth := service.NewAuthService(store, "secret", time.Hour)

	_, admin, err := auth.DummyLogin(context.Background(), domain.RoleAdmin)
	if err != nil {
		t.Fatal(err)
	}
	_, user, err := auth.DummyLogin(context.Background(), domain.RoleUser)
	if err != nil {
		t.Fatal(err)
	}
	if admin.ID != domain.DummyAdminID {
		t.Fatalf("admin id = %s, want %s", admin.ID, domain.DummyAdminID)
	}
	if user.ID != domain.DummyUserID {
		t.Fatalf("user id = %s, want %s", user.ID, domain.DummyUserID)
	}
}

func TestPasswordHashVerification(t *testing.T) {
	hash, err := service.HashPassword("strong-password")
	if err != nil {
		t.Fatal(err)
	}
	if hash == "strong-password" {
		t.Fatal("password hash must not store plaintext")
	}
	if !service.VerifyPassword("strong-password", hash) {
		t.Fatal("expected password to verify")
	}
	if service.VerifyPassword("other-password", hash) {
		t.Fatal("unexpected verification for wrong password")
	}
}
