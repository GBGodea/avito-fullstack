package service

import (
	"context"
	"strings"
	"time"

	"ai-assistant-catalog/backend/internal/domain"
)

type AssistantService struct {
	repo       AssistantRepository
	categories CategoryRepository
	clock      func() time.Time
}

type AssistantInput struct {
	Name              string   `json:"name"`
	Description       string   `json:"description"`
	CategoryID        string   `json:"categoryId"`
	Model             string   `json:"model"`
	SystemPrompt      string   `json:"systemPrompt"`
	UserPromptExample string   `json:"userPromptExample"`
	Active            *bool    `json:"active"`
	Tags              []string `json:"tags"`
}

func NewAssistantService(repo AssistantRepository, categories CategoryRepository) *AssistantService {
	return &AssistantService{repo: repo, categories: categories, clock: time.Now}
}

func (s *AssistantService) List(ctx context.Context, claims Claims, filter domain.AssistantFilter) (domain.AssistantList, error) {
	filter.Page, filter.PageSize = normalizePage(filter.Page, filter.PageSize)
	filter.UserID = claims.UserID
	if claims.Role != domain.RoleAdmin {
		filter.IncludeInactive = false
	}
	list, err := s.repo.ListAssistants(ctx, filter)
	if err != nil {
		return domain.AssistantList{}, err
	}
	if claims.Role != domain.RoleAdmin {
		for i := range list.Items {
			list.Items[i].SystemPrompt = ""
		}
	}
	return list, nil
}

func (s *AssistantService) Get(ctx context.Context, claims Claims, id string) (domain.Assistant, error) {
	assistant, err := s.repo.GetAssistant(ctx, id, claims.UserID)
	if err != nil {
		return domain.Assistant{}, err
	}
	if !assistant.Active && claims.Role != domain.RoleAdmin {
		return domain.Assistant{}, domain.NewError(domain.KindNotFound, "assistant not found")
	}
	if claims.Role != domain.RoleAdmin {
		assistant.SystemPrompt = ""
	}
	return assistant, nil
}

func (s *AssistantService) Create(ctx context.Context, claims Claims, input AssistantInput) (domain.Assistant, error) {
	if err := claims.RequireAdmin(); err != nil {
		return domain.Assistant{}, err
	}
	assistant, err := s.validateInput(ctx, input, true)
	if err != nil {
		return domain.Assistant{}, err
	}
	id, err := domain.NewUUID()
	if err != nil {
		return domain.Assistant{}, err
	}
	assistant.ID = id
	assistant.CreatedAt = s.clock()
	if err := s.repo.CreateAssistant(ctx, assistant); err != nil {
		return domain.Assistant{}, err
	}
	return s.repo.GetAssistant(ctx, assistant.ID, "")
}

func (s *AssistantService) Update(ctx context.Context, claims Claims, id string, input AssistantInput) (domain.Assistant, error) {
	if err := claims.RequireAdmin(); err != nil {
		return domain.Assistant{}, err
	}
	existing, err := s.repo.GetAssistant(ctx, id, "")
	if err != nil {
		return domain.Assistant{}, err
	}
	assistant, err := s.validateInput(ctx, input, false)
	if err != nil {
		return domain.Assistant{}, err
	}
	now := s.clock()
	assistant.ID = existing.ID
	assistant.CreatedAt = existing.CreatedAt
	assistant.UpdatedAt = &now
	if err := s.repo.UpdateAssistant(ctx, assistant); err != nil {
		return domain.Assistant{}, err
	}
	return s.repo.GetAssistant(ctx, id, "")
}

func (s *AssistantService) SetFavorite(ctx context.Context, claims Claims, assistantID string, favorite bool) error {
	if claims.UserID == "" {
		return domain.NewError(domain.KindUnauthorized, "authentication is required")
	}
	assistant, err := s.repo.GetAssistant(ctx, assistantID, claims.UserID)
	if err != nil {
		return err
	}
	if !assistant.Active && claims.Role != domain.RoleAdmin {
		return domain.NewError(domain.KindNotFound, "assistant not found")
	}
	return s.repo.SetFavorite(ctx, claims.UserID, assistantID, favorite)
}

func (s *AssistantService) Favorites(ctx context.Context, claims Claims, filter domain.AssistantFilter) (domain.AssistantList, error) {
	filter.Page, filter.PageSize = normalizePage(filter.Page, filter.PageSize)
	filter.UserID = claims.UserID
	if claims.Role != domain.RoleAdmin {
		filter.IncludeInactive = false
	}
	list, err := s.repo.ListFavoriteAssistants(ctx, claims.UserID, filter)
	if err != nil {
		return domain.AssistantList{}, err
	}
	if claims.Role != domain.RoleAdmin {
		for i := range list.Items {
			list.Items[i].SystemPrompt = ""
		}
	}
	return list, nil
}

func (s *AssistantService) validateInput(ctx context.Context, input AssistantInput, create bool) (domain.Assistant, error) {
	active := true
	if input.Active != nil {
		active = *input.Active
	}
	assistant := domain.Assistant{
		Name:              strings.TrimSpace(input.Name),
		Description:       strings.TrimSpace(input.Description),
		CategoryID:        strings.TrimSpace(input.CategoryID),
		Model:             strings.TrimSpace(input.Model),
		SystemPrompt:      strings.TrimSpace(input.SystemPrompt),
		UserPromptExample: strings.TrimSpace(input.UserPromptExample),
		Active:            active,
		Tags:              normalizeTags(input.Tags),
	}
	if assistant.Name == "" {
		return domain.Assistant{}, domain.NewError(domain.KindValidation, "assistant name is required")
	}
	if assistant.Description == "" {
		return domain.Assistant{}, domain.NewError(domain.KindValidation, "assistant description is required")
	}
	if assistant.CategoryID == "" {
		return domain.Assistant{}, domain.NewError(domain.KindValidation, "categoryId is required")
	}
	if assistant.Model == "" {
		assistant.Model = "gpt-4o-mini"
	}
	if assistant.SystemPrompt == "" {
		return domain.Assistant{}, domain.NewError(domain.KindValidation, "systemPrompt is required")
	}
	exists, err := s.categories.CategoryExists(ctx, assistant.CategoryID)
	if err != nil {
		return domain.Assistant{}, err
	}
	if !exists {
		return domain.Assistant{}, domain.NewError(domain.KindValidation, "category does not exist")
	}
	return assistant, nil
}

func normalizeTags(tags []string) []string {
	seen := map[string]struct{}{}
	out := make([]string, 0, len(tags))
	for _, tag := range tags {
		tag = strings.ToLower(strings.TrimSpace(tag))
		if tag == "" {
			continue
		}
		if len(tag) > 32 {
			tag = tag[:32]
		}
		if _, ok := seen[tag]; ok {
			continue
		}
		seen[tag] = struct{}{}
		out = append(out, tag)
	}
	return out
}

func normalizePage(page, pageSize int) (int, int) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 12
	}
	if pageSize > 100 {
		pageSize = 100
	}
	return page, pageSize
}
