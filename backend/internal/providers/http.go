package providers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/ismlint/aihub/backend/internal/gateway"
)

const maxProviderResponseBytes = 2 << 20

func doJSON(ctx context.Context, client *http.Client, method, endpoint string, headers map[string]string, requestBody any, responseBody any) error {
	body, err := json.Marshal(requestBody)
	if err != nil {
		return &gateway.ProviderError{Kind: gateway.ProviderInvalidRequest, Err: fmt.Errorf("marshal provider request: %w", err)}
	}
	request, err := http.NewRequestWithContext(ctx, method, endpoint, bytes.NewReader(body))
	if err != nil {
		return &gateway.ProviderError{Kind: gateway.ProviderInvalidRequest, Err: fmt.Errorf("create provider request: %w", err)}
	}
	request.Header.Set("Content-Type", "application/json")
	for key, value := range headers {
		request.Header.Set(key, value)
	}
	response, err := client.Do(request)
	if err != nil {
		kind := gateway.ProviderUnavailable
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
			kind = gateway.ProviderTimeout
		} else if errors.Is(err, context.Canceled) || errors.Is(ctx.Err(), context.Canceled) {
			kind = gateway.ProviderCanceled
		}
		return &gateway.ProviderError{Kind: kind, Err: err}
	}
	defer response.Body.Close()
	data, err := io.ReadAll(io.LimitReader(response.Body, maxProviderResponseBytes+1))
	if err != nil {
		return &gateway.ProviderError{Kind: gateway.ProviderMalformedResponse, Err: err}
	}
	if len(data) > maxProviderResponseBytes {
		return &gateway.ProviderError{Kind: gateway.ProviderMalformedResponse, Err: errors.New("provider response too large")}
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		providerError := &gateway.ProviderError{Kind: statusKind(response.StatusCode), Err: fmt.Errorf("provider returned HTTP %d", response.StatusCode)}
		if response.StatusCode == http.StatusTooManyRequests {
			providerError.RetryAfterSeconds = parseRetryAfter(response.Header.Get("Retry-After"), time.Now())
		}
		return providerError
	}
	if responseBody == nil || len(bytes.TrimSpace(data)) == 0 {
		return &gateway.ProviderError{Kind: gateway.ProviderMalformedResponse, Err: errors.New("empty provider response")}
	}
	if err := json.Unmarshal(data, responseBody); err != nil {
		return &gateway.ProviderError{Kind: gateway.ProviderMalformedResponse, Err: errors.New("provider response was not valid JSON")}
	}
	return nil
}

func parseRetryAfter(value string, now time.Time) *int {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	if seconds, err := strconv.Atoi(value); err == nil {
		if seconds >= 0 && seconds <= 24*60*60 {
			return &seconds
		}
		return nil
	}
	when, err := http.ParseTime(value)
	if err != nil {
		return nil
	}
	seconds := int(when.Sub(now).Seconds())
	if seconds < 0 {
		seconds = 0
	}
	if seconds > 24*60*60 {
		return nil
	}
	return &seconds
}

func statusKind(status int) gateway.ProviderErrorKind {
	switch status {
	case http.StatusUnauthorized, http.StatusForbidden:
		return gateway.ProviderAuthenticationFailure
	case http.StatusTooManyRequests:
		return gateway.ProviderRateLimited
	case http.StatusRequestTimeout, http.StatusGatewayTimeout:
		return gateway.ProviderTimeout
	case http.StatusBadRequest, http.StatusUnprocessableEntity:
		return gateway.ProviderInvalidRequest
	default:
		if status >= 500 {
			return gateway.ProviderUnavailable
		}
		return gateway.ProviderMalformedResponse
	}
}

func providerURL(baseURL, path string) string {
	return strings.TrimRight(baseURL, "/") + path
}
