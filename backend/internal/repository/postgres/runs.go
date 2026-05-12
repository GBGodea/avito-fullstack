package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"ai-assistant-catalog/backend/internal/domain"
)

func (s *Store) CreateRun(ctx context.Context, run domain.AssistantRun) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO assistant_runs(id, assistant_id, user_id, user_prompt, output, model, status, error, created_at)
		VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9)
	`, run.ID, run.AssistantID, run.UserID, run.UserPrompt, run.Output, run.Model, run.Status, run.Error, run.CreatedAt)
	return mapWriteError(err, "run already exists")
}

func (s *Store) UpdateRunResult(ctx context.Context, runID, status, output, errorMessage string) (domain.AssistantRun, error) {
	var run domain.AssistantRun
	var updatedAt sql.NullTime
	err := s.db.QueryRowContext(ctx, `
		UPDATE assistant_runs SET status=$2, output=$3, error=$4, updated_at=now()
		WHERE id=$1
		RETURNING id, assistant_id, user_id, user_prompt, output, model, status, error, created_at, updated_at
	`, runID, status, output, errorMessage).Scan(&run.ID, &run.AssistantID, &run.UserID, &run.UserPrompt, &run.Output, &run.Model, &run.Status, &run.Error, &run.CreatedAt, &updatedAt)
	if updatedAt.Valid {
		run.UpdatedAt = &updatedAt.Time
	}
	return run, mapSQLError(err, "run not found")
}

func (s *Store) ListRuns(ctx context.Context, filter domain.RunFilter) (domain.RunList, error) {
	where, args := runWhere(filter)
	countQuery := `
		SELECT count(*)
		FROM assistant_runs r
		JOIN assistants a ON a.id=r.assistant_id
		JOIN users u ON u.id=r.user_id
		` + where
	var total int
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return domain.RunList{}, err
	}
	args = append(args, filter.PageSize, (filter.Page-1)*filter.PageSize)
	query := `
		SELECT r.id, r.assistant_id, a.name, r.user_id, u.email, r.user_prompt, r.output, r.model, r.status, r.error,
		       rr.rating, r.created_at, r.updated_at
		FROM assistant_runs r
		JOIN assistants a ON a.id=r.assistant_id
		JOIN users u ON u.id=r.user_id
		LEFT JOIN run_ratings rr ON rr.run_id=r.id
		` + where + `
		ORDER BY r.created_at DESC
		LIMIT $` + fmt.Sprint(len(args)-1) + ` OFFSET $` + fmt.Sprint(len(args))
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return domain.RunList{}, err
	}
	defer rows.Close()
	items := []domain.AssistantRun{}
	for rows.Next() {
		var run domain.AssistantRun
		var rating sql.NullString
		var updatedAt sql.NullTime
		if err := rows.Scan(&run.ID, &run.AssistantID, &run.AssistantName, &run.UserID, &run.UserEmail, &run.UserPrompt, &run.Output, &run.Model, &run.Status, &run.Error, &rating, &run.CreatedAt, &updatedAt); err != nil {
			return domain.RunList{}, err
		}
		if rating.Valid {
			run.Rating = &rating.String
		}
		if updatedAt.Valid {
			run.UpdatedAt = &updatedAt.Time
		}
		items = append(items, run)
	}
	if err := rows.Err(); err != nil {
		return domain.RunList{}, err
	}
	return domain.RunList{Items: items, Page: domain.Page{Page: filter.Page, PageSize: filter.PageSize, Total: total}}, nil
}

func (s *Store) RateRun(ctx context.Context, runID, userID, rating string) error {
	result, err := s.db.ExecContext(ctx, `
		INSERT INTO run_ratings(run_id, user_id, rating)
		SELECT id, user_id, $3 FROM assistant_runs WHERE id=$1 AND user_id=$2
		ON CONFLICT (run_id) DO UPDATE SET rating=EXCLUDED.rating, updated_at=now()
	`, runID, userID, rating)
	if err != nil {
		return mapWriteError(err, "rating failed")
	}
	affected, err := result.RowsAffected()
	if err == nil && affected == 0 {
		return notFound("run not found")
	}
	return err
}

func runWhere(filter domain.RunFilter) (string, []any) {
	conditions := []string{}
	args := []any{}
	if filter.UserID != "" {
		args = append(args, filter.UserID)
		conditions = append(conditions, fmt.Sprintf("r.user_id=$%d", len(args)))
	}
	if filter.AssistantID != "" {
		args = append(args, filter.AssistantID)
		conditions = append(conditions, fmt.Sprintf("r.assistant_id=$%d", len(args)))
	}
	if filter.Status != "" {
		args = append(args, filter.Status)
		conditions = append(conditions, fmt.Sprintf("r.status=$%d", len(args)))
	}
	if len(conditions) == 0 {
		return "", args
	}
	return "WHERE " + strings.Join(conditions, " AND "), args
}
