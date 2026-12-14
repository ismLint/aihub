package providers

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/ismlint/aihub/backend/internal/gateway"
)

const GeminiBaseURL = "https://generativelanguage.googleapis.com/v1beta"

type GeminiAdapter struct {
	client  *http.Client
	baseURL string
}

func NewGeminiAdapter(client *http.Client, baseURL string) *GeminiAdapter {
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}
	if baseURL == "" {
		baseURL = GeminiBaseURL
	}
	return &GeminiAdapter{client: client, baseURL: baseURL}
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
