package providers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/ismlint/aihub/backend/internal/gateway"
)

const OpenAIBaseURL = "https://api.openai.com/v1"

type OpenAIAdapter struct {
	client       *http.Client
	streamClient *http.Client
	baseURL      string
}

func NewOpenAIAdapter(client *http.Client, baseURL string) *OpenAIAdapter {
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}
	if baseURL == "" {
		baseURL = OpenAIBaseURL
	}
	return &OpenAIAdapter{client: client, streamClient: streamHTTPClient(client), baseURL: baseURL}
}

func (a *OpenAIAdapter) ID() string { return "openai" }

type openAIRequest struct {
	Model       string            `json:"model"`
	Messages    []gateway.Message `json:"messages"`
	Temperature *float64          `json:"temperature,omitempty"`
	MaxTokens   int               `json:"max_tokens,omitempty"`
}

type openAIStreamRequest struct {
	Model         string            `json:"model"`
	Messages      []gateway.Message `json:"messages"`
	Temperature   *float64          `json:"temperature,omitempty"`
	MaxTokens     int               `json:"max_tokens,omitempty"`
	Stream        bool              `json:"stream"`
	StreamOptions struct {
		IncludeUsage bool `json:"include_usage"`
	} `json:"stream_options"`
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

type openAIStreamChunk struct {
	ID      string `json:"id"`
	Model   string `json:"model"`
	Choices []struct {
		Delta struct {
			Content string `json:"content"`
		} `json:"delta"`
		FinishReason *string `json:"finish_reason"`
	} `json:"choices"`
	Usage *struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens      int `json:"total_tokens"`
	} `json:"usage"`
}

func (a *OpenAIAdapter) Stream(ctx context.Context, apiKey string, request gateway.CompletionRequest, emit func(gateway.StreamEvent) error) error {
	body := openAIStreamRequest{Model: request.Model, Messages: request.Messages, Temperature: request.Temperature, MaxTokens: request.MaxTokens, Stream: true}
	body.StreamOptions.IncludeUsage = true
	response, err := openProviderStream(ctx, a.streamClient, providerURL(a.baseURL, "/chat/completions"), map[string]string{"Authorization": "Bearer " + apiKey}, body)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if err := emit(gateway.StreamEvent{Type: gateway.StreamMessageStart}); err != nil {
		return err
	}
	var finishReason string
	var usage *gateway.Usage
	completed := false
	err = readSSE(ctx, response.Body, func(event sseEvent) error {
		if event.Data == "[DONE]" {
			completed = true
			return errStreamDone
		}
		if event.Data == "" {
			return nil
		}
		if hasProviderError(event.Data) {
			return streamError(gateway.ProviderUnavailable, errors.New("provider returned a stream error"))
		}
		var chunk openAIStreamChunk
		if jsonErr := json.Unmarshal([]byte(event.Data), &chunk); jsonErr != nil {
			return streamError(gateway.ProviderMalformedResponse, errors.New("provider stream event was not valid JSON"))
		}
		if chunk.Usage != nil {
			usage = &gateway.Usage{PromptTokens: chunk.Usage.PromptTokens, CompletionTokens: chunk.Usage.CompletionTokens, TotalTokens: chunk.Usage.TotalTokens}
		}
		for _, choice := range chunk.Choices {
			if choice.FinishReason != nil {
				finishReason = *choice.FinishReason
			}
			if choice.Delta.Content != "" {
				if emitErr := emit(gateway.StreamEvent{Type: gateway.StreamContentDelta, Text: choice.Delta.Content}); emitErr != nil {
					return emitErr
				}
			}
		}
		return nil
	})
	if errors.Is(err, errStreamDone) {
		err = nil
	}
	if err != nil {
		return err
	}
	if !completed {
		return streamError(gateway.ProviderMalformedResponse, errors.New("provider stream ended without completion marker"))
	}
	return emit(gateway.StreamEvent{Type: gateway.StreamMessageEnd, Usage: usage, FinishReason: finishReason})
}
