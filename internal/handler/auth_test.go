package handler_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/user/inventory-app/internal/handler"
	"github.com/user/inventory-app/internal/middleware"
	"github.com/user/inventory-app/internal/model"
	"github.com/user/inventory-app/internal/testutil"
)

// newAuthServer は AuthHandler のルート (logout 含む) を Echo に登録したサーバを返す。
// logout 用には JTI を context に注入するミドルウェアを設定する。
func newAuthServer(h *handler.AuthHandler, jti string) *echo.Echo {
	e := echo.New()
	e.Validator = handler.NewValidator()
	e.POST("/auth/register", h.Register)
	e.POST("/auth/login", h.Login)
	// テスト用: JTI を context に注入するスタブミドルウェア
	jtiInjector := func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			if jti != "" {
				c.Set(middleware.JTIKey, jti)
			}
			return next(c)
		}
	}
	e.POST("/auth/logout", h.Logout, jtiInjector)
	return e
}

func TestAuthHandler_Register_OK(t *testing.T) {
	svc := &testutil.MockAuthService{
		RegisterFn: func(_ context.Context, email, _ string) (*model.User, error) {
			return &model.User{ID: 1, Email: email}, nil
		},
	}
	e := newAuthServer(handler.NewAuthHandler(svc), "")
	w := httptest.NewRecorder()
	r := newItemRequest(t, http.MethodPost, "/auth/register", map[string]any{
		"email": "user@example.com", "password": "password123",
	})
	e.ServeHTTP(w, r)
	assert.Equal(t, http.StatusCreated, w.Code)
}

func TestAuthHandler_Register_InvalidEmail(t *testing.T) {
	svc := &testutil.MockAuthService{}
	e := newAuthServer(handler.NewAuthHandler(svc), "")
	w := httptest.NewRecorder()
	r := newItemRequest(t, http.MethodPost, "/auth/register", map[string]any{
		"email": "not-an-email", "password": "password123",
	})
	e.ServeHTTP(w, r)
	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)
}

func TestAuthHandler_Register_ShortPassword(t *testing.T) {
	svc := &testutil.MockAuthService{}
	e := newAuthServer(handler.NewAuthHandler(svc), "")
	w := httptest.NewRecorder()
	r := newItemRequest(t, http.MethodPost, "/auth/register", map[string]any{
		"email": "user@example.com", "password": "short",
	})
	e.ServeHTTP(w, r)
	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)
}

func TestAuthHandler_Register_EmailAlreadyUsed(t *testing.T) {
	svc := &testutil.MockAuthService{
		RegisterFn: func(_ context.Context, _, _ string) (*model.User, error) {
			return nil, model.ErrEmailAlreadyUsed
		},
	}
	e := newAuthServer(handler.NewAuthHandler(svc), "")
	w := httptest.NewRecorder()
	r := newItemRequest(t, http.MethodPost, "/auth/register", map[string]any{
		"email": "dup@example.com", "password": "password123",
	})
	e.ServeHTTP(w, r)
	assert.Equal(t, http.StatusConflict, w.Code)
}

func TestAuthHandler_Login_OK(t *testing.T) {
	svc := &testutil.MockAuthService{
		LoginFn: func(_ context.Context, _, _ string) (string, string, error) {
			return "token-string", "jti-value", nil
		},
	}
	e := newAuthServer(handler.NewAuthHandler(svc), "")
	w := httptest.NewRecorder()
	r := newItemRequest(t, http.MethodPost, "/auth/login", map[string]any{
		"email": "user@example.com", "password": "password123",
	})
	e.ServeHTTP(w, r)
	assert.Equal(t, http.StatusOK, w.Code)
	// Cookie がセットされているか確認
	cookies := w.Result().Cookies()
	var found bool
	for _, c := range cookies {
		if c.Name == "token" {
			found = true
			assert.Equal(t, "token-string", c.Value)
		}
	}
	assert.True(t, found, "token cookie がセットされるべき")
}

func TestAuthHandler_Login_InvalidCredentials(t *testing.T) {
	svc := &testutil.MockAuthService{
		LoginFn: func(_ context.Context, _, _ string) (string, string, error) {
			return "", "", model.ErrInvalidCredentials
		},
	}
	e := newAuthServer(handler.NewAuthHandler(svc), "")
	w := httptest.NewRecorder()
	r := newItemRequest(t, http.MethodPost, "/auth/login", map[string]any{
		"email": "user@example.com", "password": "wrong",
	})
	e.ServeHTTP(w, r)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestAuthHandler_Login_InvalidBody(t *testing.T) {
	svc := &testutil.MockAuthService{}
	e := newAuthServer(handler.NewAuthHandler(svc), "")
	w := httptest.NewRecorder()
	r := newItemRequest(t, http.MethodPost, "/auth/login", map[string]any{
		"email": "not-an-email", "password": "password123",
	})
	e.ServeHTTP(w, r)
	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)
}

func TestAuthHandler_Logout_OK(t *testing.T) {
	called := false
	svc := &testutil.MockAuthService{
		LogoutFn: func(_ context.Context, jti string) error {
			called = true
			assert.Equal(t, "test-jti", jti)
			return nil
		},
	}
	e := newAuthServer(handler.NewAuthHandler(svc), "test-jti")
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/auth/logout", nil)
	e.ServeHTTP(w, r)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.True(t, called)
	// Cookie が削除されているか確認
	cookies := w.Result().Cookies()
	var found bool
	for _, c := range cookies {
		if c.Name == "token" {
			found = true
			assert.Equal(t, -1, c.MaxAge, "Cookieは削除されるべき")
		}
	}
	require.True(t, found, "token cookie の削除が行われるべき")
}

func TestAuthHandler_Logout_NoJTI(t *testing.T) {
	svc := &testutil.MockAuthService{}
	// JTI を context に注入しないサーバを作る
	e := newAuthServer(handler.NewAuthHandler(svc), "")
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/auth/logout", nil)
	e.ServeHTTP(w, r)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}
