package httpapi_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"ai-assistant-catalog/backend/internal/domain"
	"ai-assistant-catalog/backend/internal/httpapi"
	"ai-assistant-catalog/backend/internal/llm"
	"ai-assistant-catalog/backend/internal/repository/memory"
	"ai-assistant-catalog/backend/internal/service"
)

func TestAdminCreatesCategoryAndAssistantUserRunsIt(t *testing.T) {
	app := newTestApp(t)
	adminToken := app.dummyLogin(t, domain.RoleAdmin)

	category := app.createCategory(t, adminToken, "Programming")
	assistant := app.createAssistant(t, adminToken, category.ID, true)
	if assistant.SystemPrompt == "" {
		t.Fatal("admin response must include systemPrompt for editing")
	}

	userToken := app.dummyLogin(t, domain.RoleUser)
	run := app.runAssistant(t, userToken, assistant.ID, "review this Go handler")

	if run.Status != domain.RunSuccess {
		t.Fatalf("run status = %s, want success", run.Status)
	}
	if run.UserID != domain.DummyUserID {
		t.Fatalf("run userID = %s, want fixed dummy user id", run.UserID)
	}
	if !strings.Contains(run.Output, "Mock LLM response") {
		t.Fatalf("unexpected output: %q", run.Output)
	}

	var history domain.RunList
	app.getJSON(t, userToken, "/runs/my", http.StatusOK, &history)
	if history.Total != 1 || history.Items[0].ID != run.ID {
		t.Fatalf("history = %+v, want exactly created run", history)
	}
}

func TestAssistantFilteringByCategory(t *testing.T) {
	app := newTestApp(t)
	adminToken := app.dummyLogin(t, domain.RoleAdmin)
	userToken := app.dummyLogin(t, domain.RoleUser)

	programming := app.createCategory(t, adminToken, "Programming")
	food := app.createCategory(t, adminToken, "Food")
	app.createAssistantNamed(t, adminToken, programming.ID, "Code Reviewer", true)
	app.createAssistantNamed(t, adminToken, food.ID, "Home Cook", true)

	var list domain.AssistantList
	app.getJSON(t, userToken, "/assistants?categoryId="+programming.ID, http.StatusOK, &list)

	if list.Total != 1 {
		t.Fatalf("total = %d, want 1", list.Total)
	}
	if list.Items[0].CategoryID != programming.ID {
		t.Fatalf("categoryId = %s, want %s", list.Items[0].CategoryID, programming.ID)
	}
	if list.Items[0].SystemPrompt != "" {
		t.Fatal("regular user must not receive systemPrompt in assistant list")
	}
}

func TestInactiveAssistantCannotBeRun(t *testing.T) {
	app := newTestApp(t)
	adminToken := app.dummyLogin(t, domain.RoleAdmin)
	userToken := app.dummyLogin(t, domain.RoleUser)

	category := app.createCategory(t, adminToken, "Drafts")
	assistant := app.createAssistantNamed(t, adminToken, category.ID, "Disabled", false)

	var payload map[string]any
	app.postJSON(t, userToken, "/assistants/"+assistant.ID+"/run", map[string]any{"userPrompt": "hello"}, http.StatusBadRequest, &payload)
	if !strings.Contains(payload["error"].(string), "inactive") {
		t.Fatalf("error = %+v, want inactive message", payload)
	}
}

func TestProviderFailureIsSavedAsFailedRun(t *testing.T) {
	app := newTestApp(t)
	adminToken := app.dummyLogin(t, domain.RoleAdmin)
	userToken := app.dummyLogin(t, domain.RoleUser)

	category := app.createCategory(t, adminToken, "Failures")
	assistant := app.createAssistant(t, adminToken, category.ID, true)

	var response struct {
		Error string              `json:"error"`
		Run   domain.AssistantRun `json:"run"`
	}
	app.postJSON(t, userToken, "/assistants/"+assistant.ID+"/run", map[string]any{"userPrompt": "provider_error"}, http.StatusBadGateway, &response)
	if response.Run.Status != domain.RunFailed {
		t.Fatalf("run status = %s, want failed", response.Run.Status)
	}

	var history domain.RunList
	app.getJSON(t, userToken, "/runs/my?status=failed", http.StatusOK, &history)
	if history.Total != 1 || history.Items[0].ID != response.Run.ID {
		t.Fatalf("failed history = %+v, want saved failed run", history)
	}
}

func TestInfoAuthCORSRegisterLoginAndMethodErrors(t *testing.T) {
	app := newTestApp(t)

	var info map[string]any
	app.getJSON(t, "", "/_info", http.StatusOK, &info)
	if info["status"] != "ok" {
		t.Fatalf("info = %+v", info)
	}

	req := httptest.NewRequest(http.MethodPost, "/_info", nil)
	app.do(t, req, http.StatusMethodNotAllowed, &map[string]any{})

	options := httptest.NewRequest(http.MethodOptions, "/assistants", nil)
	options.Header.Set("Origin", "http://example.test")
	rec := httptest.NewRecorder()
	app.handler.ServeHTTP(rec, options)
	if rec.Code != http.StatusNoContent || rec.Header().Get("Access-Control-Allow-Origin") != "http://example.test" {
		t.Fatalf("cors status/header = %d %q", rec.Code, rec.Header().Get("Access-Control-Allow-Origin"))
	}

	var authError map[string]any
	app.getJSON(t, "", "/categories", http.StatusUnauthorized, &authError)

	var badRole map[string]any
	app.postJSON(t, "", "/dummyLogin", map[string]any{"role": "owner"}, http.StatusBadRequest, &badRole)

	var register struct {
		Token string `json:"token"`
		Role  string `json:"role"`
	}
	app.postJSON(t, "", "/auth/register", map[string]any{"email": "new@example.test", "password": "password123"}, http.StatusCreated, &register)
	if register.Token == "" || register.Role != domain.RoleUser {
		t.Fatalf("register response = %+v", register)
	}

	var login struct {
		Token string `json:"token"`
	}
	app.postJSON(t, "", "/auth/login", map[string]any{"email": "new@example.test", "password": "password123"}, http.StatusOK, &login)
	if login.Token == "" {
		t.Fatal("empty login token")
	}
	var badLogin map[string]any
	app.postJSON(t, "", "/auth/login", map[string]any{"email": "new@example.test", "password": "wrong-password"}, http.StatusUnauthorized, &badLogin)
}

func TestAdminRoutesFavoritesRatingsAndStreaming(t *testing.T) {
	app := newTestApp(t)
	adminToken := app.dummyLogin(t, domain.RoleAdmin)
	userToken := app.dummyLogin(t, domain.RoleUser)

	var forbidden map[string]any
	app.postJSON(t, userToken, "/categories", map[string]any{"name": "Forbidden"}, http.StatusForbidden, &forbidden)

	category := app.createCategory(t, adminToken, "Operations")
	active := app.createAssistantNamed(t, adminToken, category.ID, "Ops Helper", true)
	inactive := app.createAssistantNamed(t, adminToken, category.ID, "Draft Ops", false)

	var userInactive map[string]any
	app.getJSON(t, userToken, "/assistants/"+inactive.ID, http.StatusNotFound, &userInactive)
	var adminInactive domain.Assistant
	app.getJSON(t, adminToken, "/assistants/"+inactive.ID, http.StatusOK, &adminInactive)
	if adminInactive.SystemPrompt == "" {
		t.Fatal("admin must see systemPrompt")
	}

	var userCreate map[string]any
	app.postJSON(t, userToken, "/assistants", map[string]any{}, http.StatusForbidden, &userCreate)

	var updated domain.Assistant
	app.putJSON(t, adminToken, "/assistants/"+inactive.ID, map[string]any{
		"name":              "Draft Ops Live",
		"description":       "Now active",
		"categoryId":        category.ID,
		"model":             "gpt-4o-mini",
		"systemPrompt":      "Answer operationally.",
		"userPromptExample": "incident context",
		"active":            true,
		"tags":              []string{"ops"},
	}, http.StatusOK, &updated)
	if !updated.Active || updated.UpdatedAt == nil {
		t.Fatalf("updated = %+v", updated)
	}

	var adminList domain.AssistantList
	app.getJSON(t, adminToken, "/assistants?includeInactive=true&page=1&pageSize=2", http.StatusOK, &adminList)
	if adminList.Total != 2 || len(adminList.Items) != 2 {
		t.Fatalf("admin list = %+v", adminList)
	}

	var fav map[string]any
	app.postJSON(t, userToken, "/assistants/"+active.ID+"/favorite", nil, http.StatusOK, &fav)
	var favorites domain.AssistantList
	app.getJSON(t, userToken, "/favorites", http.StatusOK, &favorites)
	if favorites.Total != 1 || favorites.Items[0].ID != active.ID {
		t.Fatalf("favorites = %+v", favorites)
	}
	app.deleteJSON(t, userToken, "/assistants/"+active.ID+"/favorite", http.StatusOK, &fav)

	run := app.runAssistant(t, userToken, active.ID, "normal prompt")
	app.postJSON(t, userToken, "/runs/"+run.ID+"/rating", map[string]any{"rating": "like"}, http.StatusOK, &map[string]any{})
	app.postJSON(t, userToken, "/runs/"+run.ID+"/rating", map[string]any{"rating": "bad"}, http.StatusBadRequest, &map[string]any{})

	var myRuns domain.RunList
	app.getJSON(t, userToken, "/runs/my?status=success&page=1&pageSize=5", http.StatusOK, &myRuns)
	if myRuns.Total != 1 || myRuns.Items[0].Rating == nil || *myRuns.Items[0].Rating != domain.RatingLike {
		t.Fatalf("my runs = %+v", myRuns)
	}

	var adminRuns domain.RunList
	app.getJSON(t, adminToken, "/admin/runs?assistantId="+active.ID+"&status=success", http.StatusOK, &adminRuns)
	if adminRuns.Total != 1 {
		t.Fatalf("admin runs = %+v", adminRuns)
	}
	app.getJSON(t, userToken, "/admin/runs", http.StatusForbidden, &map[string]any{})

	streamBody := app.postRaw(t, userToken, "/assistants/"+active.ID+"/run-stream", map[string]any{"userPrompt": "stream me"}, http.StatusOK)
	if !strings.Contains(streamBody, "event: chunk") || !strings.Contains(streamBody, "event: done") {
		t.Fatalf("stream body = %s", streamBody)
	}
}

type testApp struct {
	t       *testing.T
	handler http.Handler
}

func newTestApp(t *testing.T) *testApp {
	t.Helper()
	store := memory.New()
	authSvc := service.NewAuthService(store, "test-secret", time.Hour)
	categorySvc := service.NewCategoryService(store)
	assistantSvc := service.NewAssistantService(store, store)
	runSvc := service.NewRunService(store, store, llm.NewMockProvider(), time.Second)
	handler := httpapi.NewServer(authSvc, categorySvc, assistantSvc, runSvc, "*", slog.Default()).Handler()
	return &testApp{t: t, handler: handler}
}

func (a *testApp) dummyLogin(t *testing.T, role string) string {
	t.Helper()
	var response struct {
		Token string `json:"token"`
	}
	a.postJSON(t, "", "/dummyLogin", map[string]any{"role": role}, http.StatusOK, &response)
	if response.Token == "" {
		t.Fatal("empty token")
	}
	return response.Token
}

func (a *testApp) createCategory(t *testing.T, token, name string) domain.Category {
	t.Helper()
	var category domain.Category
	a.postJSON(t, token, "/categories", map[string]any{"name": name, "description": name + " helpers"}, http.StatusCreated, &category)
	return category
}

func (a *testApp) createAssistant(t *testing.T, token, categoryID string, active bool) domain.Assistant {
	t.Helper()
	return a.createAssistantNamed(t, token, categoryID, "Assistant "+categoryID[len(categoryID)-4:], active)
}

func (a *testApp) createAssistantNamed(t *testing.T, token, categoryID, name string, active bool) domain.Assistant {
	t.Helper()
	var assistant domain.Assistant
	a.postJSON(t, token, "/assistants", map[string]any{
		"name":              name,
		"description":       "Helpful assistant",
		"categoryId":        categoryID,
		"model":             "gpt-4o-mini",
		"systemPrompt":      "Use the user context and answer concisely.",
		"userPromptExample": "example context",
		"active":            active,
		"tags":              []string{"test", "helper"},
	}, http.StatusCreated, &assistant)
	return assistant
}

func (a *testApp) runAssistant(t *testing.T, token, assistantID, userPrompt string) domain.AssistantRun {
	t.Helper()
	var run domain.AssistantRun
	a.postJSON(t, token, "/assistants/"+assistantID+"/run", map[string]any{"userPrompt": userPrompt}, http.StatusCreated, &run)
	return run
}

func (a *testApp) getJSON(t *testing.T, token, path string, wantStatus int, target any) {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	a.do(t, req, wantStatus, target)
}

func (a *testApp) postJSON(t *testing.T, token, path string, body any, wantStatus int, target any) {
	t.Helper()
	req := a.jsonRequest(t, http.MethodPost, token, path, body)
	a.do(t, req, wantStatus, target)
}

func (a *testApp) putJSON(t *testing.T, token, path string, body any, wantStatus int, target any) {
	t.Helper()
	req := a.jsonRequest(t, http.MethodPut, token, path, body)
	a.do(t, req, wantStatus, target)
}

func (a *testApp) deleteJSON(t *testing.T, token, path string, wantStatus int, target any) {
	t.Helper()
	req := httptest.NewRequest(http.MethodDelete, path, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	a.do(t, req, wantStatus, target)
}

func (a *testApp) postRaw(t *testing.T, token, path string, body any, wantStatus int) string {
	t.Helper()
	req := a.jsonRequest(t, http.MethodPost, token, path, body)
	rec := httptest.NewRecorder()
	a.handler.ServeHTTP(rec, req)
	if rec.Code != wantStatus {
		t.Fatalf("%s %s status = %d, want %d, body=%s", req.Method, req.URL.Path, rec.Code, wantStatus, rec.Body.String())
	}
	return rec.Body.String()
}

func (a *testApp) jsonRequest(t *testing.T, method, token, path string, body any) *http.Request {
	t.Helper()
	var reader *bytes.Reader
	if body == nil {
		reader = bytes.NewReader([]byte(`{}`))
	} else {
		payload, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		reader = bytes.NewReader(payload)
	}
	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	return req
}

func (a *testApp) do(t *testing.T, req *http.Request, wantStatus int, target any) {
	t.Helper()
	rec := httptest.NewRecorder()
	a.handler.ServeHTTP(rec, req)
	if rec.Code != wantStatus {
		t.Fatalf("%s %s status = %d, want %d, body=%s", req.Method, req.URL.Path, rec.Code, wantStatus, rec.Body.String())
	}
	if target != nil {
		if err := json.Unmarshal(rec.Body.Bytes(), target); err != nil {
			t.Fatalf("decode response: %v body=%s", err, rec.Body.String())
		}
	}
}
