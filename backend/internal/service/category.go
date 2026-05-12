package service

import (
	"context"
	"strings"
	"time"

	"ai-assistant-catalog/backend/internal/domain"
)

type CategoryService struct {
	repo  CategoryRepository
	clock func() time.Time
}

func NewCategoryService(repo CategoryRepository) *CategoryService {
	return &CategoryService{repo: repo, clock: time.Now}
}

func (s *CategoryService) List(ctx context.Context) ([]domain.Category, error) {
	return s.repo.ListCategories(ctx)
}

func (s *CategoryService) Create(ctx context.Context, claims Claims, name, description string) (domain.Category, error) {
	if err := claims.RequireAdmin(); err != nil {
		return domain.Category{}, err
	}
	name = strings.TrimSpace(name)
	description = strings.TrimSpace(description)
	if name == "" {
		return domain.Category{}, domain.NewError(domain.KindValidation, "category name is required")
	}
	id, err := domain.NewUUID()
	if err != nil {
		return domain.Category{}, err
	}
	category := domain.Category{ID: id, Name: name, Description: description, CreatedAt: s.clock()}
	if err := s.repo.CreateCategory(ctx, category); err != nil {
		return domain.Category{}, err
	}
	return category, nil
}
