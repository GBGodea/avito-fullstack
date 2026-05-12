package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"ai-assistant-catalog/backend/internal/domain"
	"github.com/lib/pq"
)

func (s *Store) ListAssistants(ctx context.Context, filter domain.AssistantFilter) (domain.AssistantList, error) {
	baseWhere, args := assistantWhere(filter)
	countQuery := `SELECT count(*) FROM assistants a JOIN categories c ON c.id=a.category_id ` + baseWhere
	var total int
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return domain.AssistantList{}, err
	}
	args = append(args, filter.UserID, filter.PageSize, (filter.Page-1)*filter.PageSize)
	query := `
		SELECT a.id, a.name, a.description, a.category_id, a.model, a.system_prompt, a.user_prompt_example,
		       a.active, a.tags, a.created_at, a.updated_at,
		       c.id, c.name, c.description, c.created_at,
		       EXISTS(SELECT 1 FROM favorite_assistants f WHERE f.assistant_id=a.id AND f.user_id=$` + fmt.Sprint(len(args)-2) + `)
		FROM assistants a
		JOIN categories c ON c.id=a.category_id
		` + baseWhere + `
		ORDER BY a.created_at DESC
		LIMIT $` + fmt.Sprint(len(args)-1) + ` OFFSET $` + fmt.Sprint(len(args))
	items, err := s.scanAssistants(ctx, query, args...)
	if err != nil {
		return domain.AssistantList{}, err
	}
	return domain.AssistantList{Items: items, Page: domain.Page{Page: filter.Page, PageSize: filter.PageSize, Total: total}}, nil
}

func (s *Store) ListFavoriteAssistants(ctx context.Context, userID string, filter domain.AssistantFilter) (domain.AssistantList, error) {
	baseWhere, args := assistantWhere(filter)
	args = append([]any{userID}, args...)
	countQuery := `SELECT count(*) FROM assistants a JOIN categories c ON c.id=a.category_id JOIN favorite_assistants fav ON fav.assistant_id=a.id AND fav.user_id=$1 ` + shiftWhere(baseWhere, 1)
	var total int
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return domain.AssistantList{}, err
	}
	args = append(args, filter.UserID, filter.PageSize, (filter.Page-1)*filter.PageSize)
	query := `
		SELECT a.id, a.name, a.description, a.category_id, a.model, a.system_prompt, a.user_prompt_example,
		       a.active, a.tags, a.created_at, a.updated_at,
		       c.id, c.name, c.description, c.created_at,
		       EXISTS(SELECT 1 FROM favorite_assistants f WHERE f.assistant_id=a.id AND f.user_id=$` + fmt.Sprint(len(args)-2) + `)
		FROM assistants a
		JOIN categories c ON c.id=a.category_id
		JOIN favorite_assistants fav ON fav.assistant_id=a.id AND fav.user_id=$1
		` + shiftWhere(baseWhere, 1) + `
		ORDER BY fav.created_at DESC
		LIMIT $` + fmt.Sprint(len(args)-1) + ` OFFSET $` + fmt.Sprint(len(args))
	items, err := s.scanAssistants(ctx, query, args...)
	if err != nil {
		return domain.AssistantList{}, err
	}
	return domain.AssistantList{Items: items, Page: domain.Page{Page: filter.Page, PageSize: filter.PageSize, Total: total}}, nil
}

func (s *Store) GetAssistant(ctx context.Context, id string, userID string) (domain.Assistant, error) {
	query := `
		SELECT a.id, a.name, a.description, a.category_id, a.model, a.system_prompt, a.user_prompt_example,
		       a.active, a.tags, a.created_at, a.updated_at,
		       c.id, c.name, c.description, c.created_at,
		       EXISTS(SELECT 1 FROM favorite_assistants f WHERE f.assistant_id=a.id AND f.user_id=$2)
		FROM assistants a
		JOIN categories c ON c.id=a.category_id
		WHERE a.id=$1
	`
	items, err := s.scanAssistants(ctx, query, id, userID)
	if err != nil {
		return domain.Assistant{}, err
	}
	if len(items) == 0 {
		return domain.Assistant{}, notFound("assistant not found")
	}
	return items[0], nil
}

func (s *Store) CreateAssistant(ctx context.Context, assistant domain.Assistant) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO assistants(id, name, description, category_id, model, system_prompt, user_prompt_example, active, tags, created_at)
		VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
	`, assistant.ID, assistant.Name, assistant.Description, assistant.CategoryID, assistant.Model, assistant.SystemPrompt, assistant.UserPromptExample, assistant.Active, pq.Array(assistant.Tags), assistant.CreatedAt)
	return mapWriteError(err, "assistant already exists")
}

func (s *Store) UpdateAssistant(ctx context.Context, assistant domain.Assistant) error {
	result, err := s.db.ExecContext(ctx, `
		UPDATE assistants
		SET name=$2, description=$3, category_id=$4, model=$5, system_prompt=$6, user_prompt_example=$7, active=$8, tags=$9, updated_at=$10
		WHERE id=$1
	`, assistant.ID, assistant.Name, assistant.Description, assistant.CategoryID, assistant.Model, assistant.SystemPrompt, assistant.UserPromptExample, assistant.Active, pq.Array(assistant.Tags), assistant.UpdatedAt)
	if err != nil {
		return mapWriteError(err, "assistant update failed")
	}
	affected, err := result.RowsAffected()
	if err == nil && affected == 0 {
		return notFound("assistant not found")
	}
	return err
}

func (s *Store) SetFavorite(ctx context.Context, userID, assistantID string, favorite bool) error {
	if favorite {
		_, err := s.db.ExecContext(ctx, `
			INSERT INTO favorite_assistants(user_id, assistant_id) VALUES($1,$2)
			ON CONFLICT (user_id, assistant_id) DO NOTHING
		`, userID, assistantID)
		return mapWriteError(err, "favorite already exists")
	}
	_, err := s.db.ExecContext(ctx, `DELETE FROM favorite_assistants WHERE user_id=$1 AND assistant_id=$2`, userID, assistantID)
	return err
}

func (s *Store) scanAssistants(ctx context.Context, query string, args ...any) ([]domain.Assistant, error) {
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []domain.Assistant
	for rows.Next() {
		var assistant domain.Assistant
		var category domain.Category
		var updatedAt sql.NullTime
		if err := rows.Scan(
			&assistant.ID, &assistant.Name, &assistant.Description, &assistant.CategoryID, &assistant.Model, &assistant.SystemPrompt,
			&assistant.UserPromptExample, &assistant.Active, pq.Array(&assistant.Tags), &assistant.CreatedAt, &updatedAt,
			&category.ID, &category.Name, &category.Description, &category.CreatedAt, &assistant.Favorite,
		); err != nil {
			return nil, err
		}
		if updatedAt.Valid {
			assistant.UpdatedAt = &updatedAt.Time
		}
		assistant.Category = &category
		items = append(items, assistant)
	}
	return items, rows.Err()
}

func assistantWhere(filter domain.AssistantFilter) (string, []any) {
	conditions := []string{}
	args := []any{}
	if !filter.IncludeInactive {
		conditions = append(conditions, "a.active=TRUE")
	}
	if filter.CategoryID != "" {
		args = append(args, filter.CategoryID)
		conditions = append(conditions, fmt.Sprintf("a.category_id=$%d", len(args)))
	}
	if pattern := likePattern(filter.Search); pattern != "" {
		args = append(args, pattern)
		conditions = append(conditions, fmt.Sprintf("(lower(a.name) LIKE $%d OR lower(a.description) LIKE $%d)", len(args), len(args)))
	}
	if len(conditions) == 0 {
		return "", args
	}
	return "WHERE " + strings.Join(conditions, " AND "), args
}

func shiftWhere(where string, shift int) string {
	if where == "" || shift == 0 {
		return where
	}
	shifted := where
	for i := 20; i >= 1; i-- {
		shifted = strings.ReplaceAll(shifted, fmt.Sprintf("$%d", i), fmt.Sprintf("$%d", i+shift))
	}
	return shifted
}
