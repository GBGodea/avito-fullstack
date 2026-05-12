package main

import (
	"testing"
	"time"

	"ai-assistant-catalog/backend/internal/config"
	"ai-assistant-catalog/backend/internal/llm"
)

func TestProviderSelectsMockAndOpenAI(t *testing.T) {
	mockProvider := provider(config.Config{LLMProvider: "mock", LLMTimeout: time.Second})
	if _, ok := mockProvider.(*llm.MockProvider); !ok {
		t.Fatalf("mock provider type = %T", mockProvider)
	}

	openAIProvider := provider(config.Config{LLMProvider: "openai", OpenAIBaseURL: "http://example.test", OpenAIAPIKey: "key", LLMTimeout: time.Second})
	if _, ok := openAIProvider.(*llm.OpenAIProvider); !ok {
		t.Fatalf("openai provider type = %T", openAIProvider)
	}
}
