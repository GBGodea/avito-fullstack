package postgres

import (
	"context"

	"ai-assistant-catalog/backend/internal/domain"
)

func (s *Store) CreateUser(ctx context.Context, user domain.User) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO users(id, email, password_hash, role, created_at) VALUES($1,$2,$3,$4,$5)`, user.ID, user.Email, user.PasswordHash, user.Role, user.CreatedAt)
	return mapWriteError(err, "email already registered")
}

func (s *Store) UpsertUser(ctx context.Context, user domain.User) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO users(id, email, password_hash, role, created_at)
		VALUES($1,$2,$3,$4,$5)
		ON CONFLICT (id) DO UPDATE SET email=EXCLUDED.email, role=EXCLUDED.role
	`, user.ID, user.Email, user.PasswordHash, user.Role, user.CreatedAt)
	return mapWriteError(err, "user already exists")
}

func (s *Store) GetUserByID(ctx context.Context, id string) (domain.User, error) {
	var user domain.User
	err := s.db.QueryRowContext(ctx, `SELECT id, email, password_hash, role, created_at FROM users WHERE id=$1`, id).Scan(&user.ID, &user.Email, &user.PasswordHash, &user.Role, &user.CreatedAt)
	return user, mapSQLError(err, "user not found")
}

func (s *Store) GetUserByEmail(ctx context.Context, email string) (domain.User, error) {
	var user domain.User
	err := s.db.QueryRowContext(ctx, `SELECT id, email, password_hash, role, created_at FROM users WHERE email=$1`, email).Scan(&user.ID, &user.Email, &user.PasswordHash, &user.Role, &user.CreatedAt)
	return user, mapSQLError(err, "user not found")
}
