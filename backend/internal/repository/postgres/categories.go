package postgres

import (
	"context"

	"ai-assistant-catalog/backend/internal/domain"
)

func (s *Store) ListCategories(ctx context.Context) ([]domain.Category, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, name, description, created_at FROM categories ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var categories []domain.Category
	for rows.Next() {
		var category domain.Category
		if err := rows.Scan(&category.ID, &category.Name, &category.Description, &category.CreatedAt); err != nil {
			return nil, err
		}
		categories = append(categories, category)
	}
	return categories, rows.Err()
}

func (s *Store) CreateCategory(ctx context.Context, category domain.Category) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO categories(id, name, description, created_at) VALUES($1,$2,$3,$4)`, category.ID, category.Name, category.Description, category.CreatedAt)
	return mapWriteError(err, "category name already exists")
}

func (s *Store) CategoryExists(ctx context.Context, id string) (bool, error) {
	var exists bool
	err := s.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM categories WHERE id=$1)`, id).Scan(&exists)
	return exists, err
}
