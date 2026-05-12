package memory

import (
	"context"
	"testing"
	"time"

	"ai-assistant-catalog/backend/internal/domain"
)

func TestStoreUsersCategoriesAssistantsFavoritesAndRuns(t *testing.T) {
	ctx := context.Background()
	store := New()
	user := domain.User{ID: "user-1", Email: "user@example.test", Role: domain.RoleUser, CreatedAt: time.Now()}
	if err := store.CreateUser(ctx, user); err != nil {
		t.Fatal(err)
	}
	if err := store.CreateUser(ctx, domain.User{ID: "user-2", Email: "USER@example.test", Role: domain.RoleUser}); domain.KindOf(err) != domain.KindConflict {
		t.Fatalf("duplicate user kind = %s", domain.KindOf(err))
	}
	if got, err := store.GetUserByID(ctx, user.ID); err != nil || got.Email != user.Email {
		t.Fatalf("get user by id = %+v err=%v", got, err)
	}
	if got, err := store.GetUserByEmail(ctx, "USER@example.test"); err != nil || got.ID != user.ID {
		t.Fatalf("get user by email = %+v err=%v", got, err)
	}
	if _, err := store.GetUserByID(ctx, "missing"); domain.KindOf(err) != domain.KindNotFound {
		t.Fatalf("missing user kind = %s", domain.KindOf(err))
	}

	category := domain.Category{ID: "cat-1", Name: "Programming", Description: "Code", CreatedAt: time.Now()}
	if err := store.CreateCategory(ctx, category); err != nil {
		t.Fatal(err)
	}
	if err := store.CreateCategory(ctx, domain.Category{ID: "cat-2", Name: "programming"}); domain.KindOf(err) != domain.KindConflict {
		t.Fatalf("duplicate category kind = %s", domain.KindOf(err))
	}
	categories, err := store.ListCategories(ctx)
	if err != nil || len(categories) != 1 {
		t.Fatalf("categories = %+v err=%v", categories, err)
	}

	active := domain.Assistant{ID: "assistant-1", Name: "Code Reviewer", Description: "Reviews code", CategoryID: category.ID, Model: "m", SystemPrompt: "s", Active: true, Tags: []string{"code"}, CreatedAt: time.Now()}
	inactive := domain.Assistant{ID: "assistant-2", Name: "Draft", Description: "Hidden", CategoryID: category.ID, Model: "m", SystemPrompt: "s", Active: false, CreatedAt: time.Now().Add(-time.Minute)}
	if err := store.CreateAssistant(ctx, active); err != nil {
		t.Fatal(err)
	}
	if err := store.CreateAssistant(ctx, inactive); err != nil {
		t.Fatal(err)
	}
	if err := store.CreateAssistant(ctx, domain.Assistant{ID: "bad", CategoryID: "missing"}); domain.KindOf(err) != domain.KindValidation {
		t.Fatalf("missing category kind = %s", domain.KindOf(err))
	}
	active.Name = "Reviewer"
	if err := store.UpdateAssistant(ctx, active); err != nil {
		t.Fatal(err)
	}
	if err := store.UpdateAssistant(ctx, domain.Assistant{ID: "missing", CategoryID: category.ID}); domain.KindOf(err) != domain.KindNotFound {
		t.Fatalf("missing assistant update kind = %s", domain.KindOf(err))
	}
	if err := store.SetFavorite(ctx, user.ID, active.ID, true); err != nil {
		t.Fatal(err)
	}
	favorites, err := store.ListFavoriteAssistants(ctx, user.ID, domain.AssistantFilter{Page: 1, PageSize: 10, UserID: user.ID})
	if err != nil || favorites.Total != 1 || !favorites.Items[0].Favorite {
		t.Fatalf("favorites = %+v err=%v", favorites, err)
	}
	if err := store.SetFavorite(ctx, user.ID, active.ID, false); err != nil {
		t.Fatal(err)
	}

	filtered, err := store.ListAssistants(ctx, domain.AssistantFilter{Search: "review", CategoryID: category.ID, Page: 1, PageSize: 10, UserID: user.ID})
	if err != nil || filtered.Total != 1 || filtered.Items[0].Name != "Reviewer" {
		t.Fatalf("filtered = %+v err=%v", filtered, err)
	}
	withInactive, _ := store.ListAssistants(ctx, domain.AssistantFilter{IncludeInactive: true, Page: 1, PageSize: 1})
	if withInactive.Total != 2 || len(withInactive.Items) != 1 {
		t.Fatalf("paged inactive list = %+v", withInactive)
	}

	run := domain.AssistantRun{ID: "run-1", AssistantID: active.ID, UserID: user.ID, UserPrompt: "prompt", Model: "m", Status: domain.RunPending, CreatedAt: time.Now()}
	if err := store.CreateRun(ctx, run); err != nil {
		t.Fatal(err)
	}
	updated, err := store.UpdateRunResult(ctx, run.ID, domain.RunSuccess, "output", "")
	if err != nil || updated.Status != domain.RunSuccess {
		t.Fatalf("updated run = %+v err=%v", updated, err)
	}
	if err := store.RateRun(ctx, run.ID, user.ID, domain.RatingLike); err != nil {
		t.Fatal(err)
	}
	runs, err := store.ListRuns(ctx, domain.RunFilter{UserID: user.ID, Status: domain.RunSuccess, Page: 1, PageSize: 10})
	if err != nil || runs.Total != 1 || runs.Items[0].Rating == nil || *runs.Items[0].Rating != domain.RatingLike {
		t.Fatalf("runs = %+v err=%v", runs, err)
	}
	if err := store.RateRun(ctx, "missing", user.ID, domain.RatingLike); domain.KindOf(err) != domain.KindNotFound {
		t.Fatalf("missing rate kind = %s", domain.KindOf(err))
	}
	if _, err := store.UpdateRunResult(ctx, "missing", domain.RunSuccess, "", ""); domain.KindOf(err) != domain.KindNotFound {
		t.Fatalf("missing run update kind = %s", domain.KindOf(err))
	}
}
