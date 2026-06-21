package testutil

import (
	"context"
	"time"
)

// MockSessionRepository は SessionRepository インターフェースのモック実装。
type MockSessionRepository struct {
	SaveFn   func(ctx context.Context, jti string, userID int, ttl time.Duration) error
	ExistsFn func(ctx context.Context, jti string) (bool, error)
	DeleteFn func(ctx context.Context, jti string) error
}

func (m *MockSessionRepository) Save(ctx context.Context, jti string, userID int, ttl time.Duration) error {
	return m.SaveFn(ctx, jti, userID, ttl)
}

func (m *MockSessionRepository) Exists(ctx context.Context, jti string) (bool, error) {
	return m.ExistsFn(ctx, jti)
}

func (m *MockSessionRepository) Delete(ctx context.Context, jti string) error {
	return m.DeleteFn(ctx, jti)
}
