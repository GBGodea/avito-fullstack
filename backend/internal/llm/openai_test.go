package llm

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestOpenAIProviderGenerateSuccessAndFailures(t *testing.T) {
	var seenAuth string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenAuth = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"answer"}}]}`))
	}))
	defer server.Close()

	provider := NewOpenAIProvider(server.URL, "key", server.Client())
	output, err := provider.Generate(context.Background(), Request{Model: "gpt-4o-mini", SystemPrompt: "s", UserPrompt: "u"})
	if err != nil {
		t.Fatal(err)
	}
	if output != "answer" {
		t.Fatalf("output = %q", output)
	}
	if seenAuth != "Bearer key" {
		t.Fatalf("auth header = %q", seenAuth)
	}
	chunks, errs := provider.Stream(context.Background(), Request{Model: "gpt-4o-mini", SystemPrompt: "s", UserPrompt: "u"})
	var streamed string
	for chunk := range chunks {
		streamed += chunk
	}
	if err := <-errs; err != nil {
		t.Fatal(err)
	}
	if streamed != "answer" {
		t.Fatalf("streamed = %q", streamed)
	}

	noKey := NewOpenAIProvider(server.URL, "", server.Client())
	if _, err := noKey.Generate(context.Background(), Request{}); err == nil {
		t.Fatal("expected missing key error")
	}
}

func TestOpenAIProviderHTTPErrorInvalidJSONAndStream(t *testing.T) {
	errorServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer errorServer.Close()
	if _, err := NewOpenAIProvider(errorServer.URL, "key", errorServer.Client()).Generate(context.Background(), Request{}); err == nil {
		t.Fatal("expected status error")
	}

	invalidServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`not-json`))
	}))
	defer invalidServer.Close()
	if _, err := NewOpenAIProvider(invalidServer.URL, "key", invalidServer.Client()).Generate(context.Background(), Request{}); err == nil {
		t.Fatal("expected json error")
	}

	emptyServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"choices":[]}`))
	}))
	defer emptyServer.Close()
	provider := NewOpenAIProvider(emptyServer.URL, "key", &http.Client{Timeout: time.Second})
	chunks, errs := provider.Stream(context.Background(), Request{})
	for range chunks {
	}
	if err := <-errs; err == nil {
		t.Fatal("expected stream error")
	}
}
