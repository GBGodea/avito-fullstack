package llm

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

type MockProvider struct{}

func NewMockProvider() *MockProvider {
	return &MockProvider{}
}

func (p *MockProvider) Generate(ctx context.Context, req Request) (string, error) {
	normalized := strings.ToLower(req.UserPrompt)
	switch {
	case strings.Contains(normalized, "provider_error"):
		return "", errors.New("mock provider error requested by prompt")
	case strings.Contains(normalized, "empty_response"):
		return "", nil
	case strings.Contains(normalized, "slow_response"):
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-time.After(10 * time.Second):
		}
	}

	promptPreview := strings.TrimSpace(req.UserPrompt)
	if len(promptPreview) > 120 {
		promptPreview = promptPreview[:120]
	}
	return fmt.Sprintf("Mock LLM response\nModel: %s\nSystem prompt applied: %t\nUser context: %s\nResult: deterministic assistant answer for this context.", req.Model, strings.TrimSpace(req.SystemPrompt) != "", promptPreview), nil
}

func (p *MockProvider) Stream(ctx context.Context, req Request) (<-chan string, <-chan error) {
	chunks := make(chan string)
	errs := make(chan error, 1)
	go func() {
		defer close(chunks)
		defer close(errs)
		output, err := p.Generate(ctx, req)
		if err != nil {
			errs <- err
			return
		}
		if output == "" {
			return
		}
		parts := strings.Split(output, " ")
		for i, part := range parts {
			select {
			case <-ctx.Done():
				errs <- ctx.Err()
				return
			case chunks <- part + spacing(i, len(parts)):
				time.Sleep(20 * time.Millisecond)
			}
		}
	}()
	return chunks, errs
}

func spacing(i, total int) string {
	if i == total-1 {
		return ""
	}
	return " "
}
