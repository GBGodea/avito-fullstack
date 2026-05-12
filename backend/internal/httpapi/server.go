package httpapi

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"ai-assistant-catalog/backend/internal/domain"
	"ai-assistant-catalog/backend/internal/service"
)

type Server struct {
	mux         *http.ServeMux
	auth        *service.AuthService
	categories  *service.CategoryService
	assistants  *service.AssistantService
	runs        *service.RunService
	corsOrigins string
	logger      *slog.Logger
}

func NewServer(auth *service.AuthService, categories *service.CategoryService, assistants *service.AssistantService, runs *service.RunService, corsOrigins string, logger *slog.Logger) *Server {
	if logger == nil {
		logger = slog.Default()
	}
	s := &Server{
		mux:         sMux(),
		auth:        auth,
		categories:  categories,
		assistants:  assistants,
		runs:        runs,
		corsOrigins: corsOrigins,
		logger:      logger,
	}
	s.routes()
	return s
}

func sMux() *http.ServeMux {
	return http.NewServeMux()
}

func (s *Server) Handler() http.Handler {
	return s.cors(s.mux)
}

func (s *Server) routes() {
	s.mux.HandleFunc("/_info", s.info)
	s.mux.HandleFunc("/dummyLogin", s.dummyLogin)
	s.mux.HandleFunc("/auth/register", s.register)
	s.mux.HandleFunc("/auth/login", s.login)
	s.mux.HandleFunc("/categories", s.withAuth(s.categoriesHandler))
	s.mux.HandleFunc("/assistants", s.withAuth(s.assistantsRoot))
	s.mux.HandleFunc("/assistants/", s.withAuth(s.assistantsNested))
	s.mux.HandleFunc("/favorites", s.withAuth(s.favorites))
	s.mux.HandleFunc("/runs/my", s.withAuth(s.myRuns))
	s.mux.HandleFunc("/runs/", s.withAuth(s.runsNested))
	s.mux.HandleFunc("/admin/runs", s.withAuth(s.adminRuns))
}

func (s *Server) info(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "time": time.Now().UTC()})
}

func (s *Server) dummyLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	var req struct {
		Role string `json:"role"`
	}
	if err := readJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}
	token, user, err := s.auth.DummyLogin(r.Context(), req.Role)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"token": token, "user": user, "role": user.Role})
}

func (s *Server) register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := readJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}
	token, user, err := s.auth.Register(r.Context(), req.Email, req.Password)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"token": token, "user": user, "role": user.Role})
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := readJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}
	token, user, err := s.auth.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"token": token, "user": user, "role": user.Role})
}

func (s *Server) categoriesHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		items, err := s.categories.List(r.Context())
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"items": items})
	case http.MethodPost:
		var req struct {
			Name        string `json:"name"`
			Description string `json:"description"`
		}
		if err := readJSON(r, &req); err != nil {
			writeError(w, err)
			return
		}
		category, err := s.categories.Create(r.Context(), claimsFrom(r.Context()), req.Name, req.Description)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, category)
	default:
		methodNotAllowed(w)
	}
}

func (s *Server) assistantsRoot(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		page, pageSize := pageQuery(r)
		filter := domain.AssistantFilter{
			CategoryID:      query(r, "categoryId"),
			Search:          query(r, "search"),
			IncludeInactive: boolQuery(r, "includeInactive"),
			Page:            page,
			PageSize:        pageSize,
		}
		list, err := s.assistants.List(r.Context(), claimsFrom(r.Context()), filter)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, list)
	case http.MethodPost:
		var input service.AssistantInput
		if err := readJSON(r, &input); err != nil {
			writeError(w, err)
			return
		}
		assistant, err := s.assistants.Create(r.Context(), claimsFrom(r.Context()), input)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, assistant)
	default:
		methodNotAllowed(w)
	}
}

func (s *Server) assistantsNested(w http.ResponseWriter, r *http.Request) {
	parts := splitPath(strings.TrimPrefix(r.URL.Path, "/assistants/"))
	if len(parts) == 0 || parts[0] == "" {
		http.NotFound(w, r)
		return
	}
	assistantID := parts[0]
	if len(parts) == 1 {
		switch r.Method {
		case http.MethodGet:
			assistant, err := s.assistants.Get(r.Context(), claimsFrom(r.Context()), assistantID)
			if err != nil {
				writeError(w, err)
				return
			}
			writeJSON(w, http.StatusOK, assistant)
		case http.MethodPut:
			var input service.AssistantInput
			if err := readJSON(r, &input); err != nil {
				writeError(w, err)
				return
			}
			assistant, err := s.assistants.Update(r.Context(), claimsFrom(r.Context()), assistantID, input)
			if err != nil {
				writeError(w, err)
				return
			}
			writeJSON(w, http.StatusOK, assistant)
		default:
			methodNotAllowed(w)
		}
		return
	}
	if len(parts) == 2 && parts[1] == "run" && r.Method == http.MethodPost {
		s.runAssistant(w, r, assistantID)
		return
	}
	if len(parts) == 2 && parts[1] == "run-stream" && r.Method == http.MethodPost {
		s.streamAssistant(w, r, assistantID)
		return
	}
	if len(parts) == 2 && parts[1] == "favorite" {
		if r.Method == http.MethodPost {
			err := s.assistants.SetFavorite(r.Context(), claimsFrom(r.Context()), assistantID, true)
			if err != nil {
				writeError(w, err)
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"favorite": true})
			return
		}
		if r.Method == http.MethodDelete {
			err := s.assistants.SetFavorite(r.Context(), claimsFrom(r.Context()), assistantID, false)
			if err != nil {
				writeError(w, err)
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"favorite": false})
			return
		}
	}
	http.NotFound(w, r)
}

func (s *Server) runAssistant(w http.ResponseWriter, r *http.Request, assistantID string) {
	var req struct {
		UserPrompt string `json:"userPrompt"`
	}
	if err := readJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}
	run, err := s.runs.Run(r.Context(), claimsFrom(r.Context()), assistantID, req.UserPrompt)
	if err != nil {
		if domain.KindOf(err) == domain.KindProvider {
			writeJSON(w, http.StatusBadGateway, map[string]any{"error": domain.MessageOf(err), "run": run})
			return
		}
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, run)
}

func (s *Server) streamAssistant(w http.ResponseWriter, r *http.Request, assistantID string) {
	var req struct {
		UserPrompt string `json:"userPrompt"`
	}
	if err := readJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, domain.NewError(domain.KindInternal, "streaming is not supported"))
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(http.StatusOK)
	run, err := s.runs.Stream(r.Context(), claimsFrom(r.Context()), assistantID, req.UserPrompt, func(chunk string) error {
		return writeSSE(w, flusher, "chunk", map[string]string{"chunk": chunk})
	})
	if err != nil {
		_ = writeSSE(w, flusher, "error", map[string]any{"error": domain.MessageOf(err), "run": run})
		return
	}
	_ = writeSSE(w, flusher, "done", run)
}

func (s *Server) favorites(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w)
		return
	}
	page, pageSize := pageQuery(r)
	list, err := s.assistants.Favorites(r.Context(), claimsFrom(r.Context()), domain.AssistantFilter{Page: page, PageSize: pageSize})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (s *Server) myRuns(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w)
		return
	}
	page, pageSize := pageQuery(r)
	list, err := s.runs.MyRuns(r.Context(), claimsFrom(r.Context()), domain.RunFilter{
		Status: query(r, "status"), Page: page, PageSize: pageSize,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (s *Server) adminRuns(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w)
		return
	}
	page, pageSize := pageQuery(r)
	list, err := s.runs.AdminRuns(r.Context(), claimsFrom(r.Context()), domain.RunFilter{
		Status: query(r, "status"), AssistantID: query(r, "assistantId"), Page: page, PageSize: pageSize,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (s *Server) runsNested(w http.ResponseWriter, r *http.Request) {
	parts := splitPath(strings.TrimPrefix(r.URL.Path, "/runs/"))
	if len(parts) == 2 && parts[1] == "rating" && r.Method == http.MethodPost {
		var req struct {
			Rating string `json:"rating"`
		}
		if err := readJSON(r, &req); err != nil {
			writeError(w, err)
			return
		}
		if err := s.runs.Rate(r.Context(), claimsFrom(r.Context()), parts[0], req.Rating); err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"rating": req.Rating})
		return
	}
	http.NotFound(w, r)
}

func (s *Server) withAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			writeError(w, domain.NewError(domain.KindUnauthorized, "Bearer token is required"))
			return
		}
		claims, err := s.auth.ParseToken(strings.TrimSpace(strings.TrimPrefix(header, "Bearer ")))
		if err != nil {
			writeError(w, err)
			return
		}
		next(w, r.WithContext(context.WithValue(r.Context(), claimsKey{}, claims)))
	}
}

func (s *Server) cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" && originAllowed(origin, s.corsOrigins) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

type claimsKey struct{}

func claimsFrom(ctx context.Context) service.Claims {
	claims, _ := ctx.Value(claimsKey{}).(service.Claims)
	return claims
}

func readJSON(r *http.Request, target any) error {
	defer r.Body.Close()
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return domain.Wrap(domain.KindValidation, "invalid JSON body", err)
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, err error) {
	status := statusFor(err)
	writeJSON(w, status, map[string]any{"error": domain.MessageOf(err), "kind": domain.KindOf(err)})
}

func statusFor(err error) int {
	switch domain.KindOf(err) {
	case domain.KindValidation:
		return http.StatusBadRequest
	case domain.KindUnauthorized:
		return http.StatusUnauthorized
	case domain.KindForbidden:
		return http.StatusForbidden
	case domain.KindNotFound:
		return http.StatusNotFound
	case domain.KindConflict:
		return http.StatusConflict
	case domain.KindProvider:
		return http.StatusBadGateway
	default:
		return http.StatusInternalServerError
	}
}

func methodNotAllowed(w http.ResponseWriter) {
	writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
}

func query(r *http.Request, key string) string {
	return strings.TrimSpace(r.URL.Query().Get(key))
}

func boolQuery(r *http.Request, key string) bool {
	value := strings.ToLower(strings.TrimSpace(r.URL.Query().Get(key)))
	return value == "true" || value == "1" || value == "yes"
}

func intQuery(r *http.Request, key string, fallback int) int {
	value := strings.TrimSpace(r.URL.Query().Get(key))
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func pageQuery(r *http.Request) (int, int) {
	return intQuery(r, "page", 1), intQuery(r, "pageSize", 12)
}

func splitPath(path string) []string {
	trimmed := strings.Trim(path, "/")
	if trimmed == "" {
		return nil
	}
	return strings.Split(trimmed, "/")
}

func originAllowed(origin, allowed string) bool {
	for _, item := range strings.Split(allowed, ",") {
		item = strings.TrimSpace(item)
		if item == "*" || item == origin {
			return true
		}
	}
	return false
}

func writeSSE(w http.ResponseWriter, flusher http.Flusher, event string, value any) error {
	payload, err := json.Marshal(value)
	if err != nil {
		return err
	}
	if _, err := w.Write([]byte("event: " + event + "\n")); err != nil {
		return err
	}
	if _, err := w.Write([]byte("data: " + string(payload) + "\n\n")); err != nil {
		return err
	}
	flusher.Flush()
	return nil
}
