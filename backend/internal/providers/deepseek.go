package providers

import (
	"context"
	"net/http"
	"time"

	"github.com/ismlint/aihub/backend/internal/gateway"
)

const DeepSeekBaseURL = "https://api.deepseek.com/v1"

type DeepSeekAdapter struct {
	client  *http.Client
	baseURL string
}

func NewDeepSeekAdapter(client *http.Client, baseURL string) *DeepSeekAdapter {
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}
	if baseURL == "" {
		baseURL = DeepSeekBaseURL
	}
	return &DeepSeekAdapter{client: client, baseURL: baseURL}
}

func (a *DeepSeekAdapter) ID() string { return "deepseek" }

func (a *DeepSeekAdapter) Complete(ctx context.Context, apiKey string, request gateway.CompletionRequest) (gateway.CompletionResponse, error) {
	adapter := OpenAIAdapter{client: a.client, baseURL: a.baseURL}
	return adapter.Complete(ctx, apiKey, request)
}

func (a *DeepSeekAdapter) Stream(ctx context.Context, apiKey string, request gateway.CompletionRequest, emit func(gateway.StreamEvent) error) error {
	adapter := OpenAIAdapter{client: a.client, baseURL: a.baseURL}
	return adapter.Stream(ctx, apiKey, request, emit)
}
