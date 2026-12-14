package providers

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/ismlint/aihub/backend/internal/gateway"
)

const AnthropicBaseURL = "https://api.anthropic.com/v1"

type AnthropicAdapter struct {
	client  *http.Client
	baseURL string
}

func NewAnthropicAdapter(client *http.Client, baseURL string) *AnthropicAdapter {
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}
	if baseURL == "" {
		baseURL = AnthropicBaseURL
	}
	return &AnthropicAdapter{client: client, baseURL: baseURL}
}
func (a *AnthropicAdapter) ID() string { return "anthropic" }

type anthropicRequest struct {
	Model       string            `json:"model"`
	MaxTokens   int               `json:"max_tokens"`
	System      string            `json:"system,omitempty"`
	Messages    []gateway.Message `json:"messages"`
	Temperature *float64          `json:"temperature,omitempty"`
}
type anthropicResponse struct {
	ID         string `json:"id"`
	Model      string `json:"model"`
	StopReason string `json:"stop_reason"`
	Content    []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"content"`
	Usage *struct {
		InputTokens  int `json:"input_tokens"`
		OutputTokens int `json:"output_tokens"`
	} `json:"usage"`
}

func (a *AnthropicAdapter) Complete(ctx context.Context, apiKey string, request gateway.CompletionRequest) (gateway.CompletionResponse, error) {
	body := anthropicRequest{Model: request.Model, MaxTokens: request.MaxTokens, Temperature: request.Temperature}
	if body.MaxTokens == 0 {
		body.MaxTokens = 1024
	}
	var systems []string
	for _, message := range request.Messages {
		if message.Role == "system" {
			systems = append(systems, message.Content)
		} else {
			body.Messages = append(body.Messages, message)
		}
	}
	body.System = strings.Join(systems, "\n")
	var result anthropicResponse
	if err := doJSON(ctx, a.client, http.MethodPost, providerURL(a.baseURL, "/messages"), map[string]string{"x-api-key": apiKey, "anthropic-version": "2023-06-01"}, body, &result); err != nil {
		return gateway.CompletionResponse{}, err
	}
	for _, block := range result.Content {
		if block.Type == "text" && block.Text != "" {
			var usage *gateway.Usage
			if result.Usage != nil {
				usage = &gateway.Usage{PromptTokens: result.Usage.InputTokens, CompletionTokens: result.Usage.OutputTokens, TotalTokens: result.Usage.InputTokens + result.Usage.OutputTokens}
			}
			return gateway.CompletionResponse{Model: result.Model, ProviderRequestID: result.ID, AssistantMessage: gateway.Message{Role: "assistant", Content: block.Text}, FinishReason: result.StopReason, Usage: usage}, nil
		}
	}
	return gateway.CompletionResponse{}, &gateway.ProviderError{Kind: gateway.ProviderMalformedResponse}
}
