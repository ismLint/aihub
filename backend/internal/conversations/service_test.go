package conversations

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/ismlint/aihub/backend/internal/domain"
	"github.com/ismlint/aihub/backend/internal/repository"
)

type testConversationRepo struct {
	items []domain.Conversation
}

func (r *testConversationRepo) Create(_ context.Context, value domain.Conversation) (domain.Conversation, error) {
	value.ID = uuid.New()
	value.CreatedAt = time.Now()
	value.UpdatedAt = value.CreatedAt
	r.items = append(r.items, value)
	return value, nil
}
func (r *testConversationRepo) GetByID(_ context.Context, userID, id uuid.UUID) (domain.Conversation, error) {
	for _, value := range r.items {
		if value.UserID == userID && value.ID == id {
			return value, nil
		}
	}
	return domain.Conversation{}, repository.ErrNotFound
}
func (r *testConversationRepo) ListByUser(_ context.Context, userID uuid.UUID) ([]domain.Conversation, error) {
	var result []domain.Conversation
	for _, value := range r.items {
		if value.UserID == userID {
			result = append(result, value)
		}
	}
	return result, nil
}
func (r *testConversationRepo) Delete(_ context.Context, userID, id uuid.UUID) error {
	for index, value := range r.items {
		if value.UserID == userID && value.ID == id {
			r.items = append(r.items[:index], r.items[index+1:]...)
			return nil
		}
	}
	return repository.ErrNotFound
}
func (r *testConversationRepo) Touch(context.Context, uuid.UUID, uuid.UUID) error { return nil }

type testMessageRepo struct{ items []domain.Message }

func (r *testMessageRepo) Create(_ context.Context, value domain.Message) (domain.Message, error) {
	value.ID = uuid.New()
	value.CreatedAt = time.Now()
	r.items = append(r.items, value)
	return value, nil
}
func (r *testMessageRepo) ListByConversation(_ context.Context, id uuid.UUID) ([]domain.Message, error) {
	var result []domain.Message
	for _, value := range r.items {
		if value.ConversationID == id {
			result = append(result, value)
		}
	}
	return result, nil
}

func TestServiceCreatesAndAppendsOwnerScopedData(t *testing.T) {
	conversationRepo := &testConversationRepo{}
	messageRepo := &testMessageRepo{}
	service := NewService(conversationRepo, messageRepo)
	owner := uuid.New()
	conversation, err := service.Create(context.Background(), owner, "  Chat  ", nil)
	if err != nil {
		t.Fatal(err)
	}
	if conversation.Title != "Chat" {
		t.Fatalf("title = %q", conversation.Title)
	}
	if _, err := service.Append(context.Background(), owner, conversation.ID, domain.MessageRoleUser, "hello"); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Get(context.Background(), uuid.New(), conversation.ID); err != repository.ErrNotFound {
		t.Fatalf("foreign access error = %v", err)
	}
}

func TestServiceRejectsInvalidPaginationAndContent(t *testing.T) {
	service := NewService(&testConversationRepo{}, &testMessageRepo{})
	if _, err := service.List(context.Background(), uuid.New(), MaxPageLimit+1, 0); err != ErrInvalidInput {
		t.Fatalf("pagination error = %v", err)
	}
	if _, err := service.Create(context.Background(), uuid.New(), "", nil); err != nil {
		t.Fatal(err)
	}
	conversation, _ := service.Create(context.Background(), uuid.New(), "ok", nil)
	if _, err := service.Append(context.Background(), uuid.New(), conversation.ID, domain.MessageRoleUser, " "); err != ErrInvalidInput {
		t.Fatalf("content error = %v", err)
	}
}
