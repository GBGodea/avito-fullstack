package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"ai-assistant-catalog/backend/internal/domain"
	"ai-assistant-catalog/backend/internal/llm"
)

type RunService struct {
	runs       RunRepository
	assistants AssistantRepository
	provider   llm.Provider
	timeout    time.Duration
	clock      func() time.Time
}

func NewRunService(runs RunRepository, assistants AssistantRepository, provider llm.Provider, timeout time.Duration) *RunService {
	return &RunService{runs: runs, assistants: assistants, provider: provider, timeout: timeout, clock: time.Now}
}

func (s *RunService) Run(ctx context.Context, claims Claims, assistantID, userPrompt string) (domain.AssistantRun, error) {
	userPrompt = strings.TrimSpace(userPrompt)
	if userPrompt == "" {
		return domain.AssistantRun{}, domain.NewError(domain.KindValidation, "userPrompt is required")
	}
	assistant, err := s.assistants.GetAssistant(ctx, assistantID, claims.UserID)
	if err != nil {
		return domain.AssistantRun{}, err
	}
	if !assistant.Active {
		return domain.AssistantRun{}, domain.NewError(domain.KindValidation, "inactive assistant cannot be run")
	}
	run, err := s.createPendingRun(ctx, claims.UserID, assistant, userPrompt)
	if err != nil {
		return domain.AssistantRun{}, err
	}
	output, err := s.generate(ctx, assistant, userPrompt)
	if err != nil {
		updated, updateErr := s.runs.UpdateRunResult(ctx, run.ID, domain.RunFailed, "", err.Error())
		if updateErr != nil {
			return run, updateErr
		}
		return updated, domain.Wrap(domain.KindProvider, "assistant provider failed", err)
	}
	updated, err := s.runs.UpdateRunResult(ctx, run.ID, domain.RunSuccess, output, "")
	if err != nil {
		return run, err
	}
	return updated, nil
}

func (s *RunService) Stream(ctx context.Context, claims Claims, assistantID, userPrompt string, onChunk func(string) error) (domain.AssistantRun, error) {
	userPrompt = strings.TrimSpace(userPrompt)
	if userPrompt == "" {
		return domain.AssistantRun{}, domain.NewError(domain.KindValidation, "userPrompt is required")
	}
	assistant, err := s.assistants.GetAssistant(ctx, assistantID, claims.UserID)
	if err != nil {
		return domain.AssistantRun{}, err
	}
	if !assistant.Active {
		return domain.AssistantRun{}, domain.NewError(domain.KindValidation, "inactive assistant cannot be run")
	}
	run, err := s.createPendingRun(ctx, claims.UserID, assistant, userPrompt)
	if err != nil {
		return domain.AssistantRun{}, err
	}
	timeoutCtx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()
	chunks, errs := s.provider.Stream(timeoutCtx, llm.Request{
		Model: assistant.Model, SystemPrompt: assistant.SystemPrompt, UserPrompt: userPrompt, AssistantID: assistant.ID,
	})
	var output strings.Builder
	for chunk := range chunks {
		output.WriteString(chunk)
		if err := onChunk(chunk); err != nil {
			updated, updateErr := s.runs.UpdateRunResult(context.Background(), run.ID, domain.RunFailed, "", err.Error())
			if updateErr != nil {
				return run, updateErr
			}
			return updated, err
		}
	}
	if err := <-errs; err != nil {
		updated, updateErr := s.runs.UpdateRunResult(context.Background(), run.ID, domain.RunFailed, "", err.Error())
		if updateErr != nil {
			return run, updateErr
		}
		return updated, domain.Wrap(domain.KindProvider, "assistant provider failed", err)
	}
	if strings.TrimSpace(output.String()) == "" {
		err := errors.New("provider returned empty response")
		updated, updateErr := s.runs.UpdateRunResult(context.Background(), run.ID, domain.RunFailed, "", err.Error())
		if updateErr != nil {
			return run, updateErr
		}
		return updated, domain.Wrap(domain.KindProvider, "assistant provider returned invalid response", err)
	}
	updated, err := s.runs.UpdateRunResult(context.Background(), run.ID, domain.RunSuccess, output.String(), "")
	if err != nil {
		return run, err
	}
	return updated, nil
}

func (s *RunService) MyRuns(ctx context.Context, claims Claims, filter domain.RunFilter) (domain.RunList, error) {
	filter.Page, filter.PageSize = normalizePage(filter.Page, filter.PageSize)
	filter.UserID = claims.UserID
	return s.runs.ListRuns(ctx, filter)
}

func (s *RunService) AdminRuns(ctx context.Context, claims Claims, filter domain.RunFilter) (domain.RunList, error) {
	if err := claims.RequireAdmin(); err != nil {
		return domain.RunList{}, err
	}
	filter.Page, filter.PageSize = normalizePage(filter.Page, filter.PageSize)
	return s.runs.ListRuns(ctx, filter)
}

func (s *RunService) Rate(ctx context.Context, claims Claims, runID, rating string) error {
	rating = strings.TrimSpace(rating)
	if rating != domain.RatingLike && rating != domain.RatingDislike {
		return domain.NewError(domain.KindValidation, "rating must be like or dislike")
	}
	return s.runs.RateRun(ctx, runID, claims.UserID, rating)
}

func (s *RunService) createPendingRun(ctx context.Context, userID string, assistant domain.Assistant, userPrompt string) (domain.AssistantRun, error) {
	id, err := domain.NewUUID()
	if err != nil {
		return domain.AssistantRun{}, err
	}
	run := domain.AssistantRun{
		ID:            id,
		AssistantID:   assistant.ID,
		AssistantName: assistant.Name,
		UserID:        userID,
		UserPrompt:    userPrompt,
		Model:         assistant.Model,
		Status:        domain.RunPending,
		CreatedAt:     s.clock(),
	}
	if err := s.runs.CreateRun(ctx, run); err != nil {
		return domain.AssistantRun{}, err
	}
	return run, nil
}

func (s *RunService) generate(ctx context.Context, assistant domain.Assistant, userPrompt string) (string, error) {
	timeoutCtx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()
	output, err := s.provider.Generate(timeoutCtx, llm.Request{
		Model: assistant.Model, SystemPrompt: assistant.SystemPrompt, UserPrompt: userPrompt, AssistantID: assistant.ID,
	})
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(output) == "" {
		return "", errors.New("provider returned empty response")
	}
	return output, nil
}
