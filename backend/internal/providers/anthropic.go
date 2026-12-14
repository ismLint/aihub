package providers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/ismlint/aihub/backend/internal/gateway"
)

const AnthropicBaseURL = "https://api.anthropic.com/v1"

type AnthropicAdapter struct {
	client       *http.Client
	streamClient *http.Client
	baseURL      string
}

func NewAnthropicAdapter(client *http.Client, baseURL string) *AnthropicAdapter {
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}
	if baseURL == "" {
		baseURL = AnthropicBaseURL
	}
	return &AnthropicAdapter{client: client, streamClient: streamHTTPClient(client), baseURL: baseURL}
}
func (a *AnthropicAdapter) ID() string { return "anthropic" }

type anthropicRequest struct {
	Model       string            `json:"model"`
	MaxTokens   int               `json:"max_tokens"`
	System      string            `json:"system,omitempty"`
	Messages    []gateway.Message `json:"messages"`
	Temperature *float64          `json:"temperature,omitempty"`
	Stream      bool              `json:"stream,omitempty"`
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

func (a *AnthropicAdapter) Stream(ctx context.Context, apiKey string, request gateway.CompletionRequest, emit func(gateway.StreamEvent) error) error {
	body := anthropicRequest{Model: request.Model, MaxTokens: request.MaxTokens, Temperature: request.Temperature, Stream: true}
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
	response, err := openProviderStream(ctx, a.streamClient, providerURL(a.baseURL, "/messages"), map[string]string{"x-api-key": apiKey, "anthropic-version": "2023-06-01"}, body)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if err := emit(gateway.StreamEvent{Type: gateway.StreamMessageStart}); err != nil {
		return err
	}
	var usage *gateway.Usage
	var finishReason string
	completed := false
	err = readSSE(ctx, response.Body, func(event sseEvent) error {
		if event.Data == "" || event.Name == "ping" {
			return nil
		}
		if event.Name == "error" {
			return streamError(gateway.ProviderUnavailable, errors.New("provider returned a stream error"))
		}
		switch event.Name {
		case "message_start":
			var message struct {
				Message struct {
					Usage *struct {
						InputTokens int `json:"input_tokens"`
					} `json:"usage"`
				} `json:"message"`
			}
			if jsonErr := json.Unmarshal([]byte(event.Data), &message); jsonErr != nil {
				return streamError(gateway.ProviderMalformedResponse, errors.New("provider stream event was not valid JSON"))
			}
			if message.Message.Usage != nil {
				usage = &gateway.Usage{PromptTokens: message.Message.Usage.InputTokens}
			}
		case "content_block_delta":
			var delta struct {
				Delta struct {
					Type string `json:"type"`
					Text string `json:"text"`
				} `json:"delta"`
			}
			if jsonErr := json.Unmarshal([]byte(event.Data), &delta); jsonErr != nil {
				return streamError(gateway.ProviderMalformedResponse, errors.New("provider stream event was not valid JSON"))
			}
			if delta.Delta.Type == "text_delta" && delta.Delta.Text != "" {
				if emitErr := emit(gateway.StreamEvent{Type: gateway.StreamContentDelta, Text: delta.Delta.Text}); emitErr != nil {
					return emitErr
				}
			}
		case "message_delta":
			var delta struct {
				Delta struct {
					StopReason string `json:"stop_reason"`
				} `json:"delta"`
				Usage *struct {
					OutputTokens int `json:"output_tokens"`
				} `json:"usage"`
			}
			if jsonErr := json.Unmarshal([]byte(event.Data), &delta); jsonErr != nil {
				return streamError(gateway.ProviderMalformedResponse, errors.New("provider stream event was not valid JSON"))
			}
			finishReason = delta.Delta.StopReason
			if delta.Usage != nil {
				if usage == nil {
					usage = &gateway.Usage{}
				}
				usage.CompletionTokens = delta.Usage.OutputTokens
				usage.TotalTokens = usage.PromptTokens + usage.CompletionTokens
			}
		case "message_stop":
			completed = true
			return errStreamDone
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
