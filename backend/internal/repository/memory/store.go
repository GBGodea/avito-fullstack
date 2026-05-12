package memory

import (
	"context"
	"sort"
	"strings"
	"sync"
	"time"

	"ai-assistant-catalog/backend/internal/domain"
)

type Store struct {
	mu         sync.RWMutex
	users      map[string]domain.User
	categories map[string]domain.Category
	assistants map[string]domain.Assistant
	runs       map[string]domain.AssistantRun
	favorites  map[string]map[string]struct{}
	ratings    map[string]string
}

func New() *Store {
	return &Store{
		users:      map[string]domain.User{},
		categories: map[string]domain.Category{},
		assistants: map[string]domain.Assistant{},
		runs:       map[string]domain.AssistantRun{},
		favorites:  map[string]map[string]struct{}{},
		ratings:    map[string]string{},
	}
}

func (s *Store) CreateUser(ctx context.Context, user domain.User) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, existing := range s.users {
		if strings.EqualFold(existing.Email, user.Email) {
			return domain.NewError(domain.KindConflict, "email already registered")
		}
	}
	s.users[user.ID] = user
	return nil
}

func (s *Store) GetUserByID(ctx context.Context, id string) (domain.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	user, ok := s.users[id]
	if !ok {
		return domain.User{}, domain.NewError(domain.KindNotFound, "user not found")
	}
	return user, nil
}

func (s *Store) GetUserByEmail(ctx context.Context, email string) (domain.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, user := range s.users {
		if strings.EqualFold(user.Email, email) {
			return user, nil
		}
	}
	return domain.User{}, domain.NewError(domain.KindNotFound, "user not found")
}

func (s *Store) UpsertUser(ctx context.Context, user domain.User) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if user.CreatedAt.IsZero() {
		user.CreatedAt = time.Now()
	}
	existing, ok := s.users[user.ID]
	if ok && user.PasswordHash == "" {
		user.PasswordHash = existing.PasswordHash
	}
	s.users[user.ID] = user
	return nil
}

func (s *Store) ListCategories(ctx context.Context) ([]domain.Category, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]domain.Category, 0, len(s.categories))
	for _, category := range s.categories {
		items = append(items, category)
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Name < items[j].Name })
	return items, nil
}

func (s *Store) CreateCategory(ctx context.Context, category domain.Category) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, existing := range s.categories {
		if strings.EqualFold(existing.Name, category.Name) {
			return domain.NewError(domain.KindConflict, "category name already exists")
		}
	}
	s.categories[category.ID] = category
	return nil
}

func (s *Store) CategoryExists(ctx context.Context, id string) (bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	_, ok := s.categories[id]
	return ok, nil
}

func (s *Store) ListAssistants(ctx context.Context, filter domain.AssistantFilter) (domain.AssistantList, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := s.filteredAssistants(filter, "")
	return pageAssistants(items, filter.Page, filter.PageSize), nil
}

func (s *Store) ListFavoriteAssistants(ctx context.Context, userID string, filter domain.AssistantFilter) (domain.AssistantList, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := s.filteredAssistants(filter, userID)
	return pageAssistants(items, filter.Page, filter.PageSize), nil
}

func (s *Store) GetAssistant(ctx context.Context, id string, userID string) (domain.Assistant, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	assistant, ok := s.assistants[id]
	if !ok {
		return domain.Assistant{}, domain.NewError(domain.KindNotFound, "assistant not found")
	}
	assistant = s.withCategoryAndFavorite(assistant, userID)
	return assistant, nil
}

func (s *Store) CreateAssistant(ctx context.Context, assistant domain.Assistant) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.categories[assistant.CategoryID]; !ok {
		return domain.NewError(domain.KindValidation, "referenced record does not exist")
	}
	s.assistants[assistant.ID] = assistant
	return nil
}

func (s *Store) UpdateAssistant(ctx context.Context, assistant domain.Assistant) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.assistants[assistant.ID]; !ok {
		return domain.NewError(domain.KindNotFound, "assistant not found")
	}
	if _, ok := s.categories[assistant.CategoryID]; !ok {
		return domain.NewError(domain.KindValidation, "referenced record does not exist")
	}
	s.assistants[assistant.ID] = assistant
	return nil
}

func (s *Store) SetFavorite(ctx context.Context, userID, assistantID string, favorite bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.assistants[assistantID]; !ok {
		return domain.NewError(domain.KindNotFound, "assistant not found")
	}
	if favorite {
		if s.favorites[userID] == nil {
			s.favorites[userID] = map[string]struct{}{}
		}
		s.favorites[userID][assistantID] = struct{}{}
		return nil
	}
	if s.favorites[userID] != nil {
		delete(s.favorites[userID], assistantID)
	}
	return nil
}

func (s *Store) CreateRun(ctx context.Context, run domain.AssistantRun) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.runs[run.ID] = run
	return nil
}

func (s *Store) UpdateRunResult(ctx context.Context, runID, status, output, errorMessage string) (domain.AssistantRun, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	run, ok := s.runs[runID]
	if !ok {
		return domain.AssistantRun{}, domain.NewError(domain.KindNotFound, "run not found")
	}
	now := time.Now()
	run.Status = status
	run.Output = output
	run.Error = errorMessage
	run.UpdatedAt = &now
	s.runs[runID] = run
	return s.enrichRun(run), nil
}

func (s *Store) ListRuns(ctx context.Context, filter domain.RunFilter) (domain.RunList, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]domain.AssistantRun, 0, len(s.runs))
	for _, run := range s.runs {
		if filter.UserID != "" && run.UserID != filter.UserID {
			continue
		}
		if filter.AssistantID != "" && run.AssistantID != filter.AssistantID {
			continue
		}
		if filter.Status != "" && run.Status != filter.Status {
			continue
		}
		items = append(items, s.enrichRun(run))
	}
	sort.Slice(items, func(i, j int) bool { return items[i].CreatedAt.After(items[j].CreatedAt) })
	total := len(items)
	start, end := bounds(total, filter.Page, filter.PageSize)
	return domain.RunList{Items: items[start:end], Page: domain.Page{Page: filter.Page, PageSize: filter.PageSize, Total: total}}, nil
}

func (s *Store) RateRun(ctx context.Context, runID, userID, rating string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	run, ok := s.runs[runID]
	if !ok || run.UserID != userID {
		return domain.NewError(domain.KindNotFound, "run not found")
	}
	s.ratings[runID] = rating
	return nil
}

func (s *Store) filteredAssistants(filter domain.AssistantFilter, favoritesOnlyUserID string) []domain.Assistant {
	items := make([]domain.Assistant, 0, len(s.assistants))
	for _, assistant := range s.assistants {
		if favoritesOnlyUserID != "" {
			if _, ok := s.favorites[favoritesOnlyUserID][assistant.ID]; !ok {
				continue
			}
		}
		if !filter.IncludeInactive && !assistant.Active {
			continue
		}
		if filter.CategoryID != "" && assistant.CategoryID != filter.CategoryID {
			continue
		}
		if filter.Search != "" {
			search := strings.ToLower(filter.Search)
			if !strings.Contains(strings.ToLower(assistant.Name), search) && !strings.Contains(strings.ToLower(assistant.Description), search) {
				continue
			}
		}
		items = append(items, s.withCategoryAndFavorite(assistant, filter.UserID))
	}
	sort.Slice(items, func(i, j int) bool { return items[i].CreatedAt.After(items[j].CreatedAt) })
	return items
}

func (s *Store) withCategoryAndFavorite(assistant domain.Assistant, userID string) domain.Assistant {
	if category, ok := s.categories[assistant.CategoryID]; ok {
		assistant.Category = &category
	}
	if userID != "" {
		_, assistant.Favorite = s.favorites[userID][assistant.ID]
	}
	return assistant
}

func (s *Store) enrichRun(run domain.AssistantRun) domain.AssistantRun {
	if assistant, ok := s.assistants[run.AssistantID]; ok {
		run.AssistantName = assistant.Name
	}
	if user, ok := s.users[run.UserID]; ok {
		run.UserEmail = user.Email
	}
	if rating, ok := s.ratings[run.ID]; ok {
		run.Rating = &rating
	}
	return run
}

func pageAssistants(items []domain.Assistant, page, pageSize int) domain.AssistantList {
	total := len(items)
	start, end := bounds(total, page, pageSize)
	return domain.AssistantList{Items: items[start:end], Page: domain.Page{Page: page, PageSize: pageSize, Total: total}}
}

func bounds(total, page, pageSize int) (int, int) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 12
	}
	start := (page - 1) * pageSize
	if start > total {
		return total, total
	}
	end := start + pageSize
	if end > total {
		end = total
	}
	return start, end
}
