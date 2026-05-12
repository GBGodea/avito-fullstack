package service

import (
	"context"

	"ai-assistant-catalog/backend/internal/domain"
)

type UserRepository interface {
	CreateUser(ctx context.Context, user domain.User) error
	GetUserByID(ctx context.Context, id string) (domain.User, error)
	GetUserByEmail(ctx context.Context, email string) (domain.User, error)
	UpsertUser(ctx context.Context, user domain.User) error
}

type CategoryRepository interface {
	ListCategories(ctx context.Context) ([]domain.Category, error)
	CreateCategory(ctx context.Context, category domain.Category) error
	CategoryExists(ctx context.Context, id string) (bool, error)
}

type AssistantRepository interface {
	ListAssistants(ctx context.Context, filter domain.AssistantFilter) (domain.AssistantList, error)
	GetAssistant(ctx context.Context, id string, userID string) (domain.Assistant, error)
	CreateAssistant(ctx context.Context, assistant domain.Assistant) error
	UpdateAssistant(ctx context.Context, assistant domain.Assistant) error
	SetFavorite(ctx context.Context, userID, assistantID string, favorite bool) error
	ListFavoriteAssistants(ctx context.Context, userID string, filter domain.AssistantFilter) (domain.AssistantList, error)
}

type RunRepository interface {
	CreateRun(ctx context.Context, run domain.AssistantRun) error
	UpdateRunResult(ctx context.Context, runID, status, output, errorMessage string) (domain.AssistantRun, error)
	ListRuns(ctx context.Context, filter domain.RunFilter) (domain.RunList, error)
	RateRun(ctx context.Context, runID, userID, rating string) error
}
