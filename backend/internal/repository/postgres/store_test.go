package postgres

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"ai-assistant-catalog/backend/internal/domain"
	"github.com/DATA-DOG/go-sqlmock"
	"github.com/lib/pq"
)

func TestUsersCategoriesAndHelpers(t *testing.T) {
	store, mock, cleanup := newMockStore(t)
	defer cleanup()
	ctx := context.Background()
	now := time.Now()
	user := domain.User{ID: "user-1", Email: "user@example.test", PasswordHash: "hash", Role: domain.RoleUser, CreatedAt: now}

	mock.ExpectExec("INSERT INTO users").WithArgs(user.ID, user.Email, user.PasswordHash, user.Role, user.CreatedAt).WillReturnResult(sqlmock.NewResult(1, 1))
	if err := store.CreateUser(ctx, user); err != nil {
		t.Fatal(err)
	}
	mock.ExpectExec("INSERT INTO users").WillReturnError(&pq.Error{Code: "23505"})
	if err := store.CreateUser(ctx, user); domain.KindOf(err) != domain.KindConflict {
		t.Fatalf("duplicate user kind = %s", domain.KindOf(err))
	}
	mock.ExpectExec("INSERT INTO users").WillReturnResult(sqlmock.NewResult(1, 1))
	if err := store.UpsertUser(ctx, user); err != nil {
		t.Fatal(err)
	}
	mock.ExpectQuery("SELECT id, email, password_hash, role, created_at FROM users WHERE id=").
		WithArgs(user.ID).
		WillReturnRows(sqlmock.NewRows([]string{"id", "email", "password_hash", "role", "created_at"}).AddRow(user.ID, user.Email, user.PasswordHash, user.Role, user.CreatedAt))
	if got, err := store.GetUserByID(ctx, user.ID); err != nil || got.ID != user.ID {
		t.Fatalf("get user by id = %+v err=%v", got, err)
	}
	mock.ExpectQuery("SELECT id, email, password_hash, role, created_at FROM users WHERE email=").
		WithArgs(user.Email).
		WillReturnError(sql.ErrNoRows)
	if _, err := store.GetUserByEmail(ctx, user.Email); domain.KindOf(err) != domain.KindNotFound {
		t.Fatalf("missing user kind = %s", domain.KindOf(err))
	}

	category := domain.Category{ID: "cat-1", Name: "Programming", Description: "Code", CreatedAt: now}
	mock.ExpectExec("INSERT INTO categories").WithArgs(category.ID, category.Name, category.Description, category.CreatedAt).WillReturnResult(sqlmock.NewResult(1, 1))
	if err := store.CreateCategory(ctx, category); err != nil {
		t.Fatal(err)
	}
	mock.ExpectQuery("SELECT id, name, description, created_at FROM categories ORDER BY name").
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "description", "created_at"}).AddRow(category.ID, category.Name, category.Description, category.CreatedAt))
	if got, err := store.ListCategories(ctx); err != nil || len(got) != 1 {
		t.Fatalf("categories = %+v err=%v", got, err)
	}
	mock.ExpectQuery("SELECT EXISTS").WithArgs(category.ID).WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
	if exists, err := store.CategoryExists(ctx, category.ID); err != nil || !exists {
		t.Fatalf("exists = %t err=%v", exists, err)
	}

	if domain.KindOf(mapSQLError(sql.ErrNoRows, "missing")) != domain.KindNotFound {
		t.Fatal("sql no rows must map to not found")
	}
	if domain.KindOf(mapWriteError(&pq.Error{Code: "23503"}, "conflict")) != domain.KindValidation {
		t.Fatal("foreign key violation must map to validation")
	}
	wrappedPQ := domain.Wrap(domain.KindInternal, "wrapped", &pq.Error{Code: "23505"})
	if domain.KindOf(mapWriteError(wrappedPQ, "conflict")) != domain.KindConflict {
		t.Fatal("wrapped unique violation must map to conflict")
	}
	plain := errors.New("plain")
	if mapWriteError(plain, "conflict") != plain {
		t.Fatal("plain write error should pass through")
	}
	if mapWriteError(nil, "conflict") != nil {
		t.Fatal("nil write error should stay nil")
	}
	if likePattern(" Code ") != "%code%" {
		t.Fatal("like pattern must trim and lower")
	}
	where, args := assistantWhere(domain.AssistantFilter{CategoryID: "cat", Search: "code"})
	if where == "" || len(args) != 2 {
		t.Fatalf("assistant where = %q args=%v", where, args)
	}
	if shifted := shiftWhere("WHERE a=$1 AND b=$2", 1); shifted != "WHERE a=$2 AND b=$3" {
		t.Fatalf("shifted = %q", shifted)
	}
	runWhereSQL, runArgs := runWhere(domain.RunFilter{UserID: "u", AssistantID: "a", Status: domain.RunSuccess})
	if runWhereSQL == "" || len(runArgs) != 3 {
		t.Fatalf("run where = %q args=%v", runWhereSQL, runArgs)
	}
}

func TestClose(t *testing.T) {
	if err := (*Store)(nil).Close(); err != nil {
		t.Fatal(err)
	}
	if err := (&Store{}).Close(); err != nil {
		t.Fatal(err)
	}
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	mock.ExpectClose()
	if err := (&Store{db: db}).Close(); err != nil {
		t.Fatal(err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestOpenWithCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	store, err := Open(ctx, "postgres://app:app@127.0.0.1:1/app?sslmode=disable")
	if err == nil {
		_ = store.Close()
		t.Fatal("expected open error")
	}
}

func TestAssistantsRepository(t *testing.T) {
	store, mock, cleanup := newMockStore(t)
	defer cleanup()
	ctx := context.Background()
	now := time.Now()
	assistant := domain.Assistant{
		ID: "assistant-1", Name: "Reviewer", Description: "Reviews", CategoryID: "cat-1", Model: "m",
		SystemPrompt: "s", UserPromptExample: "example", Active: true, Tags: []string{"code"}, CreatedAt: now,
	}

	mock.ExpectExec("INSERT INTO assistants").WillReturnResult(sqlmock.NewResult(1, 1))
	if err := store.CreateAssistant(ctx, assistant); err != nil {
		t.Fatal(err)
	}
	updatedAt := now.Add(time.Minute)
	assistant.UpdatedAt = &updatedAt
	mock.ExpectExec("UPDATE assistants").WillReturnResult(sqlmock.NewResult(1, 1))
	if err := store.UpdateAssistant(ctx, assistant); err != nil {
		t.Fatal(err)
	}
	mock.ExpectExec("UPDATE assistants").WillReturnResult(sqlmock.NewResult(0, 0))
	if err := store.UpdateAssistant(ctx, assistant); domain.KindOf(err) != domain.KindNotFound {
		t.Fatalf("missing update kind = %s", domain.KindOf(err))
	}

	mock.ExpectQuery("SELECT a.id, a.name").WithArgs(assistant.ID, "user-1").WillReturnRows(assistantRows(now, true))
	got, err := store.GetAssistant(ctx, assistant.ID, "user-1")
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != assistant.ID || got.Category == nil || !got.Favorite {
		t.Fatalf("assistant = %+v", got)
	}
	mock.ExpectQuery("SELECT a.id, a.name").WithArgs("missing", "").WillReturnRows(emptyAssistantRows())
	if _, err := store.GetAssistant(ctx, "missing", ""); domain.KindOf(err) != domain.KindNotFound {
		t.Fatalf("missing get kind = %s", domain.KindOf(err))
	}

	mock.ExpectQuery("SELECT count").WithArgs("cat-1").WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectQuery("SELECT a.id, a.name").WithArgs("cat-1", "user-1", 10, 0).WillReturnRows(assistantRows(now, false))
	list, err := store.ListAssistants(ctx, domain.AssistantFilter{CategoryID: "cat-1", Page: 1, PageSize: 10, UserID: "user-1"})
	if err != nil || list.Total != 1 {
		t.Fatalf("list = %+v err=%v", list, err)
	}

	mock.ExpectQuery("SELECT count").WithArgs("user-1").WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectQuery("SELECT a.id, a.name").WithArgs("user-1", "user-1", 10, 0).WillReturnRows(assistantRows(now, true))
	favorites, err := store.ListFavoriteAssistants(ctx, "user-1", domain.AssistantFilter{Page: 1, PageSize: 10, UserID: "user-1"})
	if err != nil || favorites.Total != 1 {
		t.Fatalf("favorites = %+v err=%v", favorites, err)
	}

	mock.ExpectExec("INSERT INTO favorite_assistants").WithArgs("user-1", assistant.ID).WillReturnResult(sqlmock.NewResult(1, 1))
	if err := store.SetFavorite(ctx, "user-1", assistant.ID, true); err != nil {
		t.Fatal(err)
	}
	mock.ExpectExec("DELETE FROM favorite_assistants").WithArgs("user-1", assistant.ID).WillReturnResult(sqlmock.NewResult(1, 1))
	if err := store.SetFavorite(ctx, "user-1", assistant.ID, false); err != nil {
		t.Fatal(err)
	}
}

func TestRunsRepository(t *testing.T) {
	store, mock, cleanup := newMockStore(t)
	defer cleanup()
	ctx := context.Background()
	now := time.Now()
	run := domain.AssistantRun{ID: "run-1", AssistantID: "assistant-1", UserID: "user-1", UserPrompt: "prompt", Model: "m", Status: domain.RunPending, CreatedAt: now}

	mock.ExpectExec("INSERT INTO assistant_runs").WithArgs(run.ID, run.AssistantID, run.UserID, run.UserPrompt, run.Output, run.Model, run.Status, run.Error, run.CreatedAt).WillReturnResult(sqlmock.NewResult(1, 1))
	if err := store.CreateRun(ctx, run); err != nil {
		t.Fatal(err)
	}
	mock.ExpectQuery("UPDATE assistant_runs").WithArgs(run.ID, domain.RunSuccess, "output", "").WillReturnRows(sqlmock.NewRows([]string{"id", "assistant_id", "user_id", "user_prompt", "output", "model", "status", "error", "created_at", "updated_at"}).AddRow(run.ID, run.AssistantID, run.UserID, run.UserPrompt, "output", run.Model, domain.RunSuccess, "", now, now))
	updated, err := store.UpdateRunResult(ctx, run.ID, domain.RunSuccess, "output", "")
	if err != nil || updated.Status != domain.RunSuccess {
		t.Fatalf("updated = %+v err=%v", updated, err)
	}

	mock.ExpectQuery("SELECT count").WithArgs(run.UserID, domain.RunSuccess).WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectQuery("SELECT r.id, r.assistant_id").WithArgs(run.UserID, domain.RunSuccess, 10, 0).WillReturnRows(sqlmock.NewRows([]string{
		"id", "assistant_id", "assistant_name", "user_id", "email", "user_prompt", "output", "model", "status", "error", "rating", "created_at", "updated_at",
	}).AddRow(run.ID, run.AssistantID, "Reviewer", run.UserID, "user@example.test", run.UserPrompt, "output", run.Model, domain.RunSuccess, "", domain.RatingLike, now, nil))
	list, err := store.ListRuns(ctx, domain.RunFilter{UserID: run.UserID, Status: domain.RunSuccess, Page: 1, PageSize: 10})
	if err != nil || list.Total != 1 || list.Items[0].Rating == nil {
		t.Fatalf("runs = %+v err=%v", list, err)
	}

	mock.ExpectExec("INSERT INTO run_ratings").WithArgs(run.ID, run.UserID, domain.RatingLike).WillReturnResult(sqlmock.NewResult(1, 1))
	if err := store.RateRun(ctx, run.ID, run.UserID, domain.RatingLike); err != nil {
		t.Fatal(err)
	}
	mock.ExpectExec("INSERT INTO run_ratings").WithArgs("missing", run.UserID, domain.RatingLike).WillReturnResult(sqlmock.NewResult(0, 0))
	if err := store.RateRun(ctx, "missing", run.UserID, domain.RatingLike); domain.KindOf(err) != domain.KindNotFound {
		t.Fatalf("missing rate kind = %s", domain.KindOf(err))
	}
}

func TestMigrate(t *testing.T) {
	store, mock, cleanup := newMockStore(t)
	defer cleanup()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "0001_test.sql"), []byte("CREATE TABLE test(id INT);"), 0o600); err != nil {
		t.Fatal(err)
	}

	mock.ExpectExec("CREATE TABLE IF NOT EXISTS schema_migrations").WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectQuery("SELECT EXISTS").WithArgs("0001_test.sql").WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))
	mock.ExpectBegin()
	mock.ExpectExec("CREATE TABLE test").WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("INSERT INTO schema_migrations").WithArgs("0001_test.sql").WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	if err := store.Migrate(context.Background(), dir); err != nil {
		t.Fatal(err)
	}
}

func newMockStore(t *testing.T) (*Store, sqlmock.Sqlmock, func()) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	store := &Store{db: db}
	return store, mock, func() {
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatal(err)
		}
		_ = db.Close()
	}
}

func assistantRows(now time.Time, favorite bool) *sqlmock.Rows {
	return sqlmock.NewRows([]string{
		"id", "name", "description", "category_id", "model", "system_prompt", "user_prompt_example",
		"active", "tags", "created_at", "updated_at", "category_id", "category_name", "category_description", "category_created_at", "favorite",
	}).AddRow("assistant-1", "Reviewer", "Reviews", "cat-1", "m", "s", "example", true, "{code,review}", now, nil, "cat-1", "Programming", "Code", now, favorite)
}

func emptyAssistantRows() *sqlmock.Rows {
	return sqlmock.NewRows([]string{
		"id", "name", "description", "category_id", "model", "system_prompt", "user_prompt_example",
		"active", "tags", "created_at", "updated_at", "category_id", "category_name", "category_description", "category_created_at", "favorite",
	})
}
