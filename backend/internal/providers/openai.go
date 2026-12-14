package providers

import (
	"context"
	"net/http"
	"time"

	"github.com/ismlint/aihub/backend/internal/gateway"
)

const OpenAIBaseURL = "https://api.openai.com/v1"

type OpenAIAdapter struct {
	client  *http.Client
	baseURL string
}

func NewOpenAIAdapter(client *http.Client, baseURL string) *OpenAIAdapter {
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}
	if baseURL == "" {
		baseURL = OpenAIBaseURL
	}
	return &OpenAIAdapter{client: client, baseURL: baseURL}
}

func (a *OpenAIAdapter) ID() string { return "openai" }

type openAIRequest struct {
	Model       string            `json:"model"`
	Messages    []gateway.Message `json:"messages"`
	Temperature *float64          `json:"temperature,omitempty"`
	MaxTokens   int               `json:"max_tokens,omitempty"`
}

type openAIResponse struct {
	ID      string `json:"id"`
	Model   string `json:"model"`
	Choices []struct {
		Index   int `json:"index"`
		Message struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"message"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
	Usage *struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens      int `json:"total_tokens"`
	} `json:"usage"`
}

func (a *OpenAIAdapter) Complete(ctx context.Context, apiKey string, request gateway.CompletionRequest) (gateway.CompletionResponse, error) {
	var result openAIResponse
	err := doJSON(ctx, a.client, http.MethodPost, providerURL(a.baseURL, "/chat/completions"), map[string]string{"Authorization": "Bearer " + apiKey}, openAIRequest{Model: request.Model, Messages: request.Messages, Temperature: request.Temperature, MaxTokens: request.MaxTokens}, &result)
	if err != nil {
		return gateway.CompletionResponse{}, err
	}
	if len(result.Choices) == 0 || result.Choices[0].Message.Content == "" {
		return gateway.CompletionResponse{}, &gateway.ProviderError{Kind: gateway.ProviderMalformedResponse}
	}
	choice := result.Choices[0]
	var usage *gateway.Usage
	if result.Usage != nil {
		usage = &gateway.Usage{PromptTokens: result.Usage.PromptTokens, CompletionTokens: result.Usage.CompletionTokens, TotalTokens: result.Usage.TotalTokens}
	}
	return gateway.CompletionResponse{Model: result.Model, ProviderRequestID: result.ID, AssistantMessage: gateway.Message{Role: "assistant", Content: choice.Message.Content}, Usage: usage, FinishReason: choice.FinishReason}, nil
}
