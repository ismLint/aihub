package providers

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/ismlint/aihub/backend/internal/gateway"
)

const maxProviderSSELineBytes = 1 << 20
const maxProviderSSEEventBytes = 2 << 20

var errStreamDone = errors.New("provider stream completed")

func streamHTTPClient(client *http.Client) *http.Client {
	clone := *client
	clone.Timeout = 0
	return &clone
}

type sseEvent struct {
	Name string
	Data string
}

func readSSE(ctx context.Context, body io.Reader, handle func(sseEvent) error) error {
	scanner := bufio.NewScanner(body)
	scanner.Buffer(make([]byte, 4096), maxProviderSSELineBytes)
	var name string
	var data bytes.Buffer
	dispatch := func() error {
		if name == "" && data.Len() == 0 {
			return nil
		}
		event := sseEvent{Name: name, Data: data.String()}
		name = ""
		data.Reset()
		return handle(event)
	}
	for scanner.Scan() {
		if err := ctx.Err(); err != nil {
			return err
		}
		line := strings.TrimSuffix(scanner.Text(), "\r")
		if line == "" {
			if err := dispatch(); err != nil {
				return err
			}
			continue
		}
		if strings.HasPrefix(line, ":") {
			continue
		}
		field, value, found := strings.Cut(line, ":")
		if found && strings.HasPrefix(value, " ") {
			value = strings.TrimPrefix(value, " ")
		}
		switch field {
		case "event":
			name = value
		case "data":
			if data.Len()+len(value)+1 > maxProviderSSEEventBytes {
				return &gateway.ProviderError{Kind: gateway.ProviderMalformedResponse, Err: errors.New("provider stream event too large")}
			}
			if data.Len() > 0 {
				data.WriteByte('\n')
			}
			data.WriteString(value)
		}
	}
	if err := scanner.Err(); err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
		return &gateway.ProviderError{Kind: gateway.ProviderMalformedResponse, Err: err}
	}
	if err := dispatch(); err != nil {
		return err
	}
	return nil
}

func openProviderStream(ctx context.Context, client *http.Client, endpoint string, headers map[string]string, requestBody any) (*http.Response, error) {
	body, err := json.Marshal(requestBody)
	if err != nil {
		return nil, &gateway.ProviderError{Kind: gateway.ProviderInvalidRequest, Err: fmt.Errorf("marshal provider request: %w", err)}
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, &gateway.ProviderError{Kind: gateway.ProviderInvalidRequest, Err: fmt.Errorf("create provider request: %w", err)}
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
		return nil, &gateway.ProviderError{Kind: kind, Err: err}
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		response.Body.Close()
		providerError := &gateway.ProviderError{Kind: statusKind(response.StatusCode), Err: fmt.Errorf("provider returned HTTP %d", response.StatusCode)}
		if response.StatusCode == http.StatusTooManyRequests {
			providerError.RetryAfterSeconds = parseRetryAfter(response.Header.Get("Retry-After"), time.Now())
		}
		return nil, providerError
	}
	return response, nil
}

func streamError(kind gateway.ProviderErrorKind, err error) error {
	return &gateway.ProviderError{Kind: kind, Err: err}
}

func hasProviderError(data string) bool {
	var envelope struct {
		Error json.RawMessage `json:"error"`
	}
	return json.Unmarshal([]byte(data), &envelope) == nil && len(envelope.Error) > 0 && string(envelope.Error) != "null"
}
