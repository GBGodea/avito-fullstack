package llm

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestMockProviderGenerateScenarios(t *testing.T) {
	provider := NewMockProvider()

	output, err := provider.Generate(context.Background(), Request{Model: "gpt-4o-mini", SystemPrompt: "rules", UserPrompt: "hello"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output, "Mock LLM response") {
		t.Fatalf("output = %q", output)
	}

	if _, err := provider.Generate(context.Background(), Request{UserPrompt: "provider_error"}); err == nil {
		t.Fatal("expected provider error")
	}

	empty, err := provider.Generate(context.Background(), Request{UserPrompt: "empty_response"})
	if err != nil {
		t.Fatal(err)
	}
	if empty != "" {
		t.Fatalf("empty response = %q", empty)
	}
}

func TestMockProviderTimeoutAndStream(t *testing.T) {
	provider := NewMockProvider()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Millisecond)
	defer cancel()
	if _, err := provider.Generate(ctx, Request{UserPrompt: "slow_response"}); err == nil {
		t.Fatal("expected timeout")
	}

	chunks, errs := provider.Stream(context.Background(), Request{Model: "m", SystemPrompt: "s", UserPrompt: "stream me"})
	var output strings.Builder
	for chunk := range chunks {
		output.WriteString(chunk)
	}
	if err := <-errs; err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output.String(), "stream me") {
		t.Fatalf("stream output = %q", output.String())
	}
}
