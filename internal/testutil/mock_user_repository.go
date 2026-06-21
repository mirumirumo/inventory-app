package testutil

import (
	"context"

	"github.com/user/inventory-app/internal/model"
)

// MockUserRepository は UserRepository インターフェースのモック実装。
type MockUserRepository struct {
	CreateFn      func(ctx context.Context, user *model.User) error
	FindByEmailFn func(ctx context.Context, email string) (*model.User, error)
}

func (m *MockUserRepository) Create(ctx context.Context, user *model.User) error {
	return m.CreateFn(ctx, user)
}

func (m *MockUserRepository) FindByEmail(ctx context.Context, email string) (*model.User, error) {
	return m.FindByEmailFn(ctx, email)
}
