package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/ismlint/aihub/backend/internal/auth"
	providercrypto "github.com/ismlint/aihub/backend/internal/crypto"
	"github.com/ismlint/aihub/backend/internal/domain"
	"github.com/ismlint/aihub/backend/internal/gateway"
	"github.com/ismlint/aihub/backend/internal/middleware"
	"github.com/ismlint/aihub/backend/internal/repository"
)

type streamConnections struct{ connection domain.ProviderConnection }

func (f streamConnections) Create(context.Context, domain.ProviderConnection) (domain.ProviderConnection, error) {
	return f.connection, nil
}
func (f streamConnections) GetByID(_ context.Context, userID, id uuid.UUID) (domain.ProviderConnection, error) {
	if userID != f.connection.UserID || id != f.connection.ID {
		return domain.ProviderConnection{}, repository.ErrNotFound
	}
	return f.connection, nil
}
func (f streamConnections) ListByUser(context.Context, uuid.UUID) ([]domain.ProviderConnection, error) {
	return nil, nil
}
func (f streamConnections) Update(context.Context, uuid.UUID, uuid.UUID, *string, *repository.EncryptedCredential) (domain.ProviderConnection, error) {
	return f.connection, nil
}
func (f streamConnections) Delete(context.Context, uuid.UUID, uuid.UUID) error { return nil }

type testStreamAdapter struct{ afterStart bool }

func (a testStreamAdapter) ID() string { return "openai" }
func (a testStreamAdapter) Complete(context.Context, string, gateway.CompletionRequest) (gateway.CompletionResponse, error) {
	return gateway.CompletionResponse{}, nil
}
func (a testStreamAdapter) Stream(_ context.Context, _ string, _ gateway.CompletionRequest, emit func(gateway.StreamEvent) error) error {
	if err := emit(gateway.StreamEvent{Type: gateway.StreamMessageStart}); err != nil {
		return err
	}
	if a.afterStart {
		return &gateway.ProviderError{Kind: gateway.ProviderUnavailable}
	}
	if err := emit(gateway.StreamEvent{Type: gateway.StreamContentDelta, Text: "hello"}); err != nil {
		return err
	}
	return emit(gateway.StreamEvent{Type: gateway.StreamMessageEnd, FinishReason: "stop"})
}

type flushRecorder struct {
	*httptest.ResponseRecorder
	flushes int
}

func (w *flushRecorder) Flush() { w.flushes++; w.ResponseRecorder.Flush() }

func streamHandlerFixture(t *testing.T, adapter gateway.StreamAdapter) (*ChatHandler, *auth.TokenManager, uuid.UUID, uuid.UUID) {
	t.Helper()
	box, err := providercrypto.NewSecretBox(make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}
	ciphertext, nonce, err := box.Encrypt([]byte("test-key"))
	if err != nil {
		t.Fatal(err)
	}
	userID, connectionID := uuid.New(), uuid.New()
	connection := domain.ProviderConnection{ID: connectionID, UserID: userID, Provider: "openai", EncryptedAPIKey: ciphertext, APIKeyNonce: nonce}
	service := gateway.NewService(streamConnections{connection: connection}, box, adapter.(gateway.Adapter))
	manager, err := auth.NewTokenManager(auth.TokenConfig{Secret: "01234567890123456789012345678901", Issuer: "test", Audience: "test", AccessTTL: time.Minute})
	if err != nil {
		t.Fatal(err)
	}
	return NewChatHandler(service), manager, userID, connectionID
}

func TestChatStreamUnauthorized(t *testing.T) {
	handler := NewChatHandler(nil)
	recorder := &flushRecorder{ResponseRecorder: httptest.NewRecorder()}
	request := httptest.NewRequest(http.MethodPost, "/completions/stream", strings.NewReader(`{}`))
	handler.Stream(recorder, request)
	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d", recorder.Code)
	}
}

func TestChatStreamSendsOrderedFlushedEvents(t *testing.T) {
	handler, manager, userID, connectionID := streamHandlerFixture(t, testStreamAdapter{})
	token, _, err := manager.IssueAccess(userID, uuid.New(), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	recorder := &flushRecorder{ResponseRecorder: httptest.NewRecorder()}
	request := httptest.NewRequest(http.MethodPost, "/completions/stream", strings.NewReader(streamJSON(connectionID.String())))
	request.Header.Set("Authorization", "Bearer "+token)
	protected := middleware.Authenticate(manager)(http.HandlerFunc(handler.Stream))
	protected.ServeHTTP(recorder, request)
	body := recorder.Body.String()
	if recorder.Code != http.StatusOK || !strings.HasPrefix(recorder.Header().Get("Content-Type"), "text/event-stream") || recorder.flushes < 3 {
		t.Fatalf("status=%d headers=%v flushes=%d body=%s", recorder.Code, recorder.Header(), recorder.flushes, body)
	}
	if !strings.Contains(body, "event: message_start") || strings.Index(body, "event: message_start") > strings.Index(body, "event: content_delta") || strings.Index(body, "event: content_delta") > strings.Index(body, "event: message_end") {
		t.Fatalf("unexpected event ordering: %s", body)
	}
	if strings.Contains(body, "test-key") {
		t.Fatal("stream response leaked credential")
	}
}

func TestChatStreamProviderErrorBeforeAndAfterStart(t *testing.T) {
	before := &streamErrorAdapter{afterStart: false}
	handler, manager, userID, connectionID := streamHandlerFixture(t, before)
	token, _, _ := manager.IssueAccess(userID, uuid.New(), time.Now())
	recorder := &flushRecorder{ResponseRecorder: httptest.NewRecorder()}
	request := httptest.NewRequest(http.MethodPost, "/completions/stream", strings.NewReader(streamJSON(connectionID.String())))
	request.Header.Set("Authorization", "Bearer "+token)
	middleware.Authenticate(manager)(http.HandlerFunc(handler.Stream)).ServeHTTP(recorder, request)
	if recorder.Code != http.StatusServiceUnavailable || strings.Contains(recorder.Header().Get("Content-Type"), "text/event-stream") {
		t.Fatalf("pre-stream error status=%d headers=%v", recorder.Code, recorder.Header())
	}

	after := &streamErrorAdapter{afterStart: true}
	handler, manager, userID, connectionID = streamHandlerFixture(t, after)
	token, _, _ = manager.IssueAccess(userID, uuid.New(), time.Now())
	recorder = &flushRecorder{ResponseRecorder: httptest.NewRecorder()}
	request = httptest.NewRequest(http.MethodPost, "/completions/stream", strings.NewReader(streamJSON(connectionID.String())))
	request.Header.Set("Authorization", "Bearer "+token)
	middleware.Authenticate(manager)(http.HandlerFunc(handler.Stream)).ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), "event: error") {
		t.Fatalf("post-stream error status=%d body=%s", recorder.Code, recorder.Body.String())
	}
}

type streamErrorAdapter struct{ afterStart bool }

func (a *streamErrorAdapter) ID() string { return "openai" }
func (a *streamErrorAdapter) Complete(context.Context, string, gateway.CompletionRequest) (gateway.CompletionResponse, error) {
	return gateway.CompletionResponse{}, nil
}
func (a *streamErrorAdapter) Stream(_ context.Context, _ string, _ gateway.CompletionRequest, emit func(gateway.StreamEvent) error) error {
	if a.afterStart {
		_ = emit(gateway.StreamEvent{Type: gateway.StreamMessageStart})
	}
	return &gateway.ProviderError{Kind: gateway.ProviderUnavailable}
}

func streamJSON(connectionID string) string {
	return `{"provider_connection_id":"` + connectionID + `","model":"test-model","messages":[{"role":"user","content":"hi"}]}`
}
