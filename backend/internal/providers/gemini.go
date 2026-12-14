package providers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/ismlint/aihub/backend/internal/gateway"
)

const GeminiBaseURL = "https://generativelanguage.googleapis.com/v1beta"

type GeminiAdapter struct {
	client       *http.Client
	streamClient *http.Client
	baseURL      string
}

func NewGeminiAdapter(client *http.Client, baseURL string) *GeminiAdapter {
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}
	if baseURL == "" {
		baseURL = GeminiBaseURL
	}
	return &GeminiAdapter{client: client, streamClient: streamHTTPClient(client), baseURL: baseURL}
}
func (a *GeminiAdapter) ID() string { return "gemini" }

type geminiPart struct {
	Text string `json:"text"`
}
type geminiContent struct {
	Role  string       `json:"role"`
	Parts []geminiPart `json:"parts"`
}
type geminiRequest struct {
	Contents          []geminiContent `json:"contents"`
	SystemInstruction *geminiContent  `json:"systemInstruction,omitempty"`
	GenerationConfig  struct {
		Temperature     *float64 `json:"temperature,omitempty"`
		MaxOutputTokens int      `json:"maxOutputTokens,omitempty"`
	} `json:"generationConfig"`
}
type geminiResponse struct {
	Candidates []struct {
		Content      geminiContent `json:"content"`
		FinishReason string        `json:"finishReason"`
	} `json:"candidates"`
	UsageMetadata *struct {
		PromptTokenCount     int `json:"promptTokenCount"`
		CandidatesTokenCount int `json:"candidatesTokenCount"`
		TotalTokenCount      int `json:"totalTokenCount"`
	} `json:"usageMetadata"`
}

func (a *GeminiAdapter) Complete(ctx context.Context, apiKey string, request gateway.CompletionRequest) (gateway.CompletionResponse, error) {
	body := geminiRequest{}
	for _, message := range request.Messages {
		if message.Role == "system" {
			if body.SystemInstruction == nil {
				body.SystemInstruction = &geminiContent{}
			}
			body.SystemInstruction.Parts = append(body.SystemInstruction.Parts, geminiPart{Text: message.Content})
			continue
		}
		role := "user"
		if message.Role == "assistant" {
			role = "model"
		}
		body.Contents = append(body.Contents, geminiContent{Role: role, Parts: []geminiPart{{Text: message.Content}}})
	}
	body.GenerationConfig.Temperature, body.GenerationConfig.MaxOutputTokens = request.Temperature, request.MaxTokens
	endpoint := providerURL(a.baseURL, "/models/"+url.PathEscape(request.Model)+":generateContent")
	var result geminiResponse
	if err := doJSON(ctx, a.client, http.MethodPost, endpoint, map[string]string{"x-goog-api-key": apiKey}, body, &result); err != nil {
		return gateway.CompletionResponse{}, err
	}
	if len(result.Candidates) == 0 || len(result.Candidates[0].Content.Parts) == 0 || strings.TrimSpace(result.Candidates[0].Content.Parts[0].Text) == "" {
		return gateway.CompletionResponse{}, &gateway.ProviderError{Kind: gateway.ProviderMalformedResponse}
	}
	choice := result.Candidates[0]
	var usage *gateway.Usage
	if result.UsageMetadata != nil {
		usage = &gateway.Usage{PromptTokens: result.UsageMetadata.PromptTokenCount, CompletionTokens: result.UsageMetadata.CandidatesTokenCount, TotalTokens: result.UsageMetadata.TotalTokenCount}
	}
	return gateway.CompletionResponse{Model: request.Model, AssistantMessage: gateway.Message{Role: "assistant", Content: choice.Content.Parts[0].Text}, FinishReason: choice.FinishReason, Usage: usage}, nil
}

func (a *GeminiAdapter) Stream(ctx context.Context, apiKey string, request gateway.CompletionRequest, emit func(gateway.StreamEvent) error) error {
	body := geminiRequest{}
	for _, message := range request.Messages {
		if message.Role == "system" {
			if body.SystemInstruction == nil {
				body.SystemInstruction = &geminiContent{}
			}
			body.SystemInstruction.Parts = append(body.SystemInstruction.Parts, geminiPart{Text: message.Content})
			continue
		}
		role := "user"
		if message.Role == "assistant" {
			role = "model"
		}
		body.Contents = append(body.Contents, geminiContent{Role: role, Parts: []geminiPart{{Text: message.Content}}})
	}
	body.GenerationConfig.Temperature, body.GenerationConfig.MaxOutputTokens = request.Temperature, request.MaxTokens
	endpoint := providerURL(a.baseURL, "/models/"+url.PathEscape(request.Model)+":streamGenerateContent") + "?alt=sse"
	response, err := openProviderStream(ctx, a.streamClient, endpoint, map[string]string{"x-goog-api-key": apiKey}, body)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if err := emit(gateway.StreamEvent{Type: gateway.StreamMessageStart}); err != nil {
		return err
	}
	var finishReason string
	var usage *gateway.Usage
	var contentSeen bool
	err = readSSE(ctx, response.Body, func(event sseEvent) error {
		if event.Data == "" {
			return nil
		}
		if hasProviderError(event.Data) {
			return streamError(gateway.ProviderUnavailable, errors.New("provider returned a stream error"))
		}
		var chunk geminiResponse
		if jsonErr := json.Unmarshal([]byte(event.Data), &chunk); jsonErr != nil {
			return streamError(gateway.ProviderMalformedResponse, errors.New("provider stream event was not valid JSON"))
		}
		if chunk.UsageMetadata != nil {
			usage = &gateway.Usage{PromptTokens: chunk.UsageMetadata.PromptTokenCount, CompletionTokens: chunk.UsageMetadata.CandidatesTokenCount, TotalTokens: chunk.UsageMetadata.TotalTokenCount}
		}
		for _, candidate := range chunk.Candidates {
			if candidate.FinishReason != "" {
				finishReason = candidate.FinishReason
			}
			for _, part := range candidate.Content.Parts {
				if part.Text != "" {
					contentSeen = true
					if emitErr := emit(gateway.StreamEvent{Type: gateway.StreamContentDelta, Text: part.Text}); emitErr != nil {
						return emitErr
					}
				}
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	if !contentSeen {
		return streamError(gateway.ProviderMalformedResponse, errors.New("provider stream contained no content"))
	}
	return emit(gateway.StreamEvent{Type: gateway.StreamMessageEnd, Usage: usage, FinishReason: finishReason})
}
