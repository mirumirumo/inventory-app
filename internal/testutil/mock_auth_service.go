package testutil

import (
	"context"

	"github.com/user/inventory-app/internal/model"
)

// MockAuthService は AuthService インターフェースのモック実装。
type MockAuthService struct {
	RegisterFn func(ctx context.Context, email, password string) (*model.User, error)
	LoginFn    func(ctx context.Context, email, password string) (string, string, error)
	LogoutFn   func(ctx context.Context, jti string) error
}

func (m *MockAuthService) Register(ctx context.Context, email, password string) (*model.User, error) {
	return m.RegisterFn(ctx, email, password)
}

func (m *MockAuthService) Login(ctx context.Context, email, password string) (string, string, error) {
	return m.LoginFn(ctx, email, password)
}

func (m *MockAuthService) Logout(ctx context.Context, jti string) error {
	return m.LogoutFn(ctx, jti)
}
