package providers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ismlint/aihub/backend/internal/gateway"
)

func testRequest() gateway.CompletionRequest {
	return gateway.CompletionRequest{Model: "test-model", Messages: []gateway.Message{{Role: "system", Content: "Be concise"}, {Role: "user", Content: "Hello"}}, MaxTokens: 32}
}

func TestOpenAIAdapter(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-key" {
			t.Errorf("missing auth")
		}
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body["model"] != "test-model" {
			t.Errorf("unexpected body")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"req-1","model":"test-model","choices":[{"message":{"content":"Hi"},"finish_reason":"stop"}],"usage":{"prompt_tokens":1,"completion_tokens":2,"total_tokens":3}}`))
	}))
	defer server.Close()
	result, err := NewOpenAIAdapter(server.Client(), server.URL).Complete(context.Background(), "test-key", testRequest())
	if err != nil || result.AssistantMessage.Content != "Hi" || result.Usage.TotalTokens != 3 {
		t.Fatalf("result=%+v err=%v", result, err)
	}
}

func TestGeminiAdapter(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("x-goog-api-key") != "test-key" {
			t.Errorf("missing Gemini API key header")
		}
		if strings.Contains(r.URL.String(), "test-key") || r.URL.Query().Get("key") != "" {
			t.Errorf("API key leaked into URL: %s", r.URL.String())
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"candidates":[{"content":{"parts":[{"text":"Hi"}]},"finishReason":"STOP"}],"usageMetadata":{"promptTokenCount":1,"candidatesTokenCount":2,"totalTokenCount":3}}`))
	}))
	defer server.Close()
	result, err := NewGeminiAdapter(server.Client(), server.URL).Complete(context.Background(), "test-key", testRequest())
	if err != nil || result.AssistantMessage.Content != "Hi" {
		t.Fatalf("result=%+v err=%v", result, err)
	}
}

func TestUsageIsOmittedWhenProviderDoesNotReturnIt(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"id":"req-1","model":"test-model","choices":[{"message":{"content":"Hi"},"finish_reason":"stop"}]}`))
	}))
	defer server.Close()
	result, err := NewOpenAIAdapter(server.Client(), server.URL).Complete(context.Background(), "test-key", testRequest())
	if err != nil {
		t.Fatal(err)
	}
	if result.Usage != nil {
		t.Fatalf("usage = %+v, want omitted", result.Usage)
	}
}

func TestAnthropicAdapter(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("x-api-key") != "test-key" || r.Header.Get("anthropic-version") == "" {
			t.Errorf("missing auth headers")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"msg-1","model":"test-model","stop_reason":"end_turn","content":[{"type":"text","text":"Hi"}],"usage":{"input_tokens":1,"output_tokens":2}}`))
	}))
	defer server.Close()
	result, err := NewAnthropicAdapter(server.Client(), server.URL).Complete(context.Background(), "test-key", testRequest())
	if err != nil || result.AssistantMessage.Content != "Hi" || result.Usage.TotalTokens != 3 {
		t.Fatalf("result=%+v err=%v", result, err)
	}
}

func TestProviderErrorDoesNotExposeBody(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "secret provider details", http.StatusUnauthorized)
	}))
	defer server.Close()
	_, err := NewOpenAIAdapter(server.Client(), server.URL).Complete(context.Background(), "test-key", testRequest())
	if err == nil || !strings.Contains(err.Error(), string(gateway.ProviderAuthenticationFailure)) || strings.Contains(err.Error(), "secret") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestProviderErrorDoesNotExposeSensitiveURL(t *testing.T) {
	secretURL := "https://provider.test/v1?key=super-secret-key"
	err := (&gateway.ProviderError{Kind: gateway.ProviderUnavailable, Err: errors.New("request failed: " + secretURL)}).Error()
	if strings.Contains(err, "super-secret-key") || strings.Contains(err, secretURL) {
		t.Fatalf("provider error exposed sensitive URL: %s", err)
	}
}

func TestRetryAfterParsing(t *testing.T) {
	if value := parseRetryAfter("120", time.Now()); value == nil || *value != 120 {
		t.Fatalf("valid Retry-After = %v", value)
	}
	if value := parseRetryAfter("not-valid", time.Now()); value != nil {
		t.Fatalf("invalid Retry-After = %v", *value)
	}
	if value := parseRetryAfter("999999", time.Now()); value != nil {
		t.Fatalf("unbounded Retry-After = %v", *value)
	}
}

func TestRateLimitCarriesSafeRetryAfter(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "120")
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer server.Close()
	_, err := NewOpenAIAdapter(server.Client(), server.URL).Complete(context.Background(), "test-key", testRequest())
	var providerErr *gateway.ProviderError
	if !errors.As(err, &providerErr) || providerErr.RetryAfterSeconds == nil || *providerErr.RetryAfterSeconds != 120 {
		t.Fatalf("rate limit error = %+v", err)
	}
}

func TestProviderContextTimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(100 * time.Millisecond):
		}
	}))
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	_, err := NewOpenAIAdapter(server.Client(), server.URL).Complete(ctx, "test-key", testRequest())
	var providerErr *gateway.ProviderError
	if !errors.As(err, &providerErr) || providerErr.Kind != gateway.ProviderTimeout || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal("expected timeout")
	}
}

func TestProviderContextCancellationIsNotUnavailable(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	}))
	defer server.Close()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := NewOpenAIAdapter(server.Client(), server.URL).Complete(ctx, "test-key", testRequest())
	var providerErr *gateway.ProviderError
	if !errors.As(err, &providerErr) || providerErr.Kind != gateway.ProviderCanceled || !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation error = %+v", err)
	}
}
