package service_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"ai-assistant-catalog/backend/internal/domain"
	"ai-assistant-catalog/backend/internal/llm"
	"ai-assistant-catalog/backend/internal/repository/memory"
	"ai-assistant-catalog/backend/internal/service"
)

func TestAuthRegisterLoginAndTokenErrors(t *testing.T) {
	ctx := context.Background()
	store := memory.New()
	auth := service.NewAuthService(store, "secret", time.Hour)

	if _, _, err := auth.Register(ctx, "bad-email", "password123"); domain.KindOf(err) != domain.KindValidation {
		t.Fatalf("invalid email kind = %s", domain.KindOf(err))
	}
	if _, _, err := auth.Register(ctx, "user@example.test", "short"); domain.KindOf(err) != domain.KindValidation {
		t.Fatalf("short password kind = %s", domain.KindOf(err))
	}

	token, user, err := auth.Register(ctx, "User@Example.Test", "password123")
	if err != nil {
		t.Fatal(err)
	}
	if user.Role != domain.RoleUser || user.PasswordHash == "" || user.PasswordHash == "password123" {
		t.Fatalf("public user = %+v", user)
	}
	if _, _, err := auth.Login(ctx, "user@example.test", "wrong-password"); domain.KindOf(err) != domain.KindUnauthorized {
		t.Fatalf("bad login kind = %s", domain.KindOf(err))
	}
	loginToken, loginUser, err := auth.Login(ctx, "user@example.test", "password123")
	if err != nil {
		t.Fatal(err)
	}
	if loginToken == "" || loginUser.Email != "user@example.test" {
		t.Fatalf("login token/user = %s %+v", loginToken, loginUser)
	}
	claims, err := auth.ParseToken(token)
	if err != nil {
		t.Fatal(err)
	}
	if claims.UserID != user.ID || claims.Role != domain.RoleUser {
		t.Fatalf("claims = %+v", claims)
	}
	if claims.String() == "" {
		t.Fatal("claims string must be non-empty")
	}
	if _, err := auth.ParseToken("bad.token"); domain.KindOf(err) != domain.KindUnauthorized {
		t.Fatalf("bad token kind = %s", domain.KindOf(err))
	}
	if _, err := auth.ParseToken(token + "tampered"); domain.KindOf(err) != domain.KindUnauthorized {
		t.Fatalf("tampered token kind = %s", domain.KindOf(err))
	}

	expiredAuth := service.NewAuthService(store, "secret", -time.Hour)
	expired, _, err := expiredAuth.DummyLogin(ctx, domain.RoleUser)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := expiredAuth.ParseToken(expired); domain.KindOf(err) != domain.KindUnauthorized {
		t.Fatalf("expired token kind = %s", domain.KindOf(err))
	}
}

func TestCategoryServiceAuthorizationAndList(t *testing.T) {
	ctx := context.Background()
	store := memory.New()
	categories := service.NewCategoryService(store)
	admin := service.Claims{UserID: domain.DummyAdminID, Role: domain.RoleAdmin}
	user := service.Claims{UserID: domain.DummyUserID, Role: domain.RoleUser}

	if _, err := categories.Create(ctx, user, "Food", "Recipes"); domain.KindOf(err) != domain.KindForbidden {
		t.Fatalf("user create kind = %s", domain.KindOf(err))
	}
	if _, err := categories.Create(ctx, admin, "", "No name"); domain.KindOf(err) != domain.KindValidation {
		t.Fatalf("empty name kind = %s", domain.KindOf(err))
	}
	category, err := categories.Create(ctx, admin, " Food ", " Recipes ")
	if err != nil {
		t.Fatal(err)
	}
	if category.Name != "Food" || category.Description != "Recipes" {
		t.Fatalf("category was not trimmed: %+v", category)
	}
	list, err := categories.List(ctx)
	if err != nil || len(list) != 1 {
		t.Fatalf("list = %+v err=%v", list, err)
	}
}

func TestAssistantServiceListGetUpdateAndFavorites(t *testing.T) {
	ctx := context.Background()
	store := memory.New()
	categories := service.NewCategoryService(store)
	assistants := service.NewAssistantService(store, store)
	admin := service.Claims{UserID: domain.DummyAdminID, Role: domain.RoleAdmin}
	user := service.Claims{UserID: domain.DummyUserID, Role: domain.RoleUser}
	category, err := categories.Create(ctx, admin, "Programming", "Code")
	if err != nil {
		t.Fatal(err)
	}

	active, err := assistants.Create(ctx, admin, service.AssistantInput{
		Name: " Reviewer ", Description: " Reviews code ", CategoryID: category.ID, Model: "", SystemPrompt: " Prompt ",
		UserPromptExample: "example", Tags: []string{"Code", "code", "LongLongLongLongLongLongLongLongLong"},
	})
	if err != nil {
		t.Fatal(err)
	}
	falseValue := false
	inactive, err := assistants.Create(ctx, admin, service.AssistantInput{
		Name: "Draft", Description: "Hidden", CategoryID: category.ID, Model: "m", SystemPrompt: "s", Active: &falseValue,
	})
	if err != nil {
		t.Fatal(err)
	}
	if active.Model != "gpt-4o-mini" || len(active.Tags) != 2 {
		t.Fatalf("defaults/tags = %+v", active)
	}

	userList, err := assistants.List(ctx, user, domain.AssistantFilter{IncludeInactive: true, Page: -1, PageSize: 500})
	if err != nil || userList.Total != 1 || userList.Items[0].SystemPrompt != "" {
		t.Fatalf("user list = %+v err=%v", userList, err)
	}
	adminList, err := assistants.List(ctx, admin, domain.AssistantFilter{IncludeInactive: true, Page: 1, PageSize: 10})
	if err != nil || adminList.Total != 2 || adminList.Items[0].SystemPrompt == "" {
		t.Fatalf("admin list = %+v err=%v", adminList, err)
	}
	if _, err := assistants.Get(ctx, user, inactive.ID); domain.KindOf(err) != domain.KindNotFound {
		t.Fatalf("inactive user get kind = %s", domain.KindOf(err))
	}
	adminInactive, err := assistants.Get(ctx, admin, inactive.ID)
	if err != nil || adminInactive.SystemPrompt == "" {
		t.Fatalf("admin inactive = %+v err=%v", adminInactive, err)
	}

	trueValue := true
	updated, err := assistants.Update(ctx, admin, inactive.ID, service.AssistantInput{
		Name: "Draft Live", Description: "Visible", CategoryID: category.ID, Model: "m2", SystemPrompt: "s2", Active: &trueValue,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !updated.Active || updated.UpdatedAt == nil {
		t.Fatalf("updated = %+v", updated)
	}
	if _, err := assistants.Update(ctx, user, active.ID, service.AssistantInput{}); domain.KindOf(err) != domain.KindForbidden {
		t.Fatalf("user update kind = %s", domain.KindOf(err))
	}
	if err := assistants.SetFavorite(ctx, user, active.ID, true); err != nil {
		t.Fatal(err)
	}
	favorites, err := assistants.Favorites(ctx, user, domain.AssistantFilter{Page: 1, PageSize: 10})
	if err != nil || favorites.Total != 1 || favorites.Items[0].SystemPrompt != "" {
		t.Fatalf("favorites = %+v err=%v", favorites, err)
	}
	if err := assistants.SetFavorite(ctx, user, active.ID, false); err != nil {
		t.Fatal(err)
	}
}

func TestRunServiceScenarios(t *testing.T) {
	ctx := context.Background()
	store := memory.New()
	categories := service.NewCategoryService(store)
	assistants := service.NewAssistantService(store, store)
	runs := service.NewRunService(store, store, llm.NewMockProvider(), 2*time.Second)
	admin := service.Claims{UserID: domain.DummyAdminID, Role: domain.RoleAdmin}
	user := service.Claims{UserID: domain.DummyUserID, Role: domain.RoleUser}
	_ = store.UpsertUser(ctx, domain.User{ID: user.UserID, Email: "user@example.test", Role: domain.RoleUser})
	_ = store.UpsertUser(ctx, domain.User{ID: admin.UserID, Email: "admin@example.test", Role: domain.RoleAdmin})
	category, err := categories.Create(ctx, admin, "Programming", "Code")
	if err != nil {
		t.Fatal(err)
	}
	assistant, err := assistants.Create(ctx, admin, service.AssistantInput{
		Name: "Reviewer", Description: "Reviews", CategoryID: category.ID, Model: "m", SystemPrompt: "s",
	})
	if err != nil {
		t.Fatal(err)
	}
	inactiveValue := false
	inactive, err := assistants.Create(ctx, admin, service.AssistantInput{
		Name: "Inactive", Description: "No", CategoryID: category.ID, Model: "m", SystemPrompt: "s", Active: &inactiveValue,
	})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := runs.Run(ctx, user, assistant.ID, ""); domain.KindOf(err) != domain.KindValidation {
		t.Fatalf("empty prompt kind = %s", domain.KindOf(err))
	}
	if _, err := runs.Run(ctx, user, inactive.ID, "hello"); domain.KindOf(err) != domain.KindValidation {
		t.Fatalf("inactive kind = %s", domain.KindOf(err))
	}
	success, err := runs.Run(ctx, user, assistant.ID, "hello")
	if err != nil || success.Status != domain.RunSuccess {
		t.Fatalf("success run = %+v err=%v", success, err)
	}
	failed, err := runs.Run(ctx, user, assistant.ID, "provider_error")
	if domain.KindOf(err) != domain.KindProvider || failed.Status != domain.RunFailed {
		t.Fatalf("provider failure run = %+v err=%v", failed, err)
	}
	empty, err := runs.Run(ctx, user, assistant.ID, "empty_response")
	if domain.KindOf(err) != domain.KindProvider || empty.Status != domain.RunFailed {
		t.Fatalf("empty failure run = %+v err=%v", empty, err)
	}
	myRuns, err := runs.MyRuns(ctx, user, domain.RunFilter{Page: 1, PageSize: 10})
	if err != nil || myRuns.Total != 3 {
		t.Fatalf("my runs = %+v err=%v", myRuns, err)
	}
	if _, err := runs.AdminRuns(ctx, user, domain.RunFilter{}); domain.KindOf(err) != domain.KindForbidden {
		t.Fatalf("user admin runs kind = %s", domain.KindOf(err))
	}
	adminRuns, err := runs.AdminRuns(ctx, admin, domain.RunFilter{Status: domain.RunSuccess, Page: 1, PageSize: 10})
	if err != nil || adminRuns.Total != 1 {
		t.Fatalf("admin runs = %+v err=%v", adminRuns, err)
	}
	if err := runs.Rate(ctx, user, success.ID, "bad"); domain.KindOf(err) != domain.KindValidation {
		t.Fatalf("bad rating kind = %s", domain.KindOf(err))
	}
	if err := runs.Rate(ctx, user, success.ID, domain.RatingLike); err != nil {
		t.Fatal(err)
	}
	var streamed strings.Builder
	streamRun, err := runs.Stream(ctx, user, assistant.ID, "stream context", func(chunk string) error {
		streamed.WriteString(chunk)
		return nil
	})
	if err != nil || streamRun.Status != domain.RunSuccess || !strings.Contains(streamed.String(), "stream context") {
		t.Fatalf("stream run = %+v output=%q err=%v", streamRun, streamed.String(), err)
	}
	if _, err := runs.Stream(ctx, user, assistant.ID, "", func(chunk string) error { return nil }); domain.KindOf(err) != domain.KindValidation {
		t.Fatalf("empty stream prompt kind = %s", domain.KindOf(err))
	}
	if _, err := runs.Stream(ctx, user, inactive.ID, "hello", func(chunk string) error { return nil }); domain.KindOf(err) != domain.KindValidation {
		t.Fatalf("inactive stream kind = %s", domain.KindOf(err))
	}
	emptyStream, err := runs.Stream(ctx, user, assistant.ID, "empty_response", func(chunk string) error { return nil })
	if domain.KindOf(err) != domain.KindProvider || emptyStream.Status != domain.RunFailed {
		t.Fatalf("empty stream run = %+v err=%v", emptyStream, err)
	}
	clientErr := errors.New("client disconnected")
	callbackRun, err := runs.Stream(ctx, user, assistant.ID, "stream context", func(chunk string) error {
		return clientErr
	})
	if !errors.Is(err, clientErr) || callbackRun.Status != domain.RunFailed {
		t.Fatalf("callback stream run = %+v err=%v", callbackRun, err)
	}
}
