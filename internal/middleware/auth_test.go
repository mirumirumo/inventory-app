package middleware_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/user/inventory-app/internal/middleware"
	"github.com/user/inventory-app/internal/testutil"
)

const testSecret = "test-secret-key"

// makeJWT は指定のクレームでJWTを生成する。
func makeJWT(t *testing.T, userID int, jti string, expiresAt time.Time) string {
	t.Helper()
	claims := jwt.RegisteredClaims{
		ID:        jti,
		Subject:   strconv.Itoa(userID),
		ExpiresAt: jwt.NewNumericDate(expiresAt),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(testSecret))
	require.NoError(t, err)
	return signed
}

// okEchoHandler はechoの次ハンドラとして使い、コンテキストからuserID/JTIを検証する。
func okEchoHandler(t *testing.T, wantUserID int, wantJTI string) echo.HandlerFunc {
	return func(c echo.Context) error {
		t.Helper()
		uid, ok := middleware.UserIDFromEcho(c)
		assert.True(t, ok)
		assert.Equal(t, wantUserID, uid)
		jti, ok := middleware.JTIFromEcho(c)
		assert.True(t, ok)
		assert.Equal(t, wantJTI, jti)
		return c.NoContent(http.StatusOK)
	}
}

// runMiddleware は Authenticate ミドルウェアを実行し、戻り値errorとレコーダーを返す。
func runMiddleware(sessionRepo *testutil.MockSessionRepository, req *http.Request, next echo.HandlerFunc) (error, *httptest.ResponseRecorder) {
	e := echo.New()
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	mw := middleware.Authenticate(testSecret, sessionRepo)
	return mw(next)(c), rec
}

// assertUnauthorized は middleware が *echo.HTTPError(401) を返すことを検証する。
func assertUnauthorized(t *testing.T, err error) {
	t.Helper()
	require.Error(t, err)
	httpErr, ok := err.(*echo.HTTPError)
	require.True(t, ok, "戻り値は *echo.HTTPError 型であるべき")
	assert.Equal(t, http.StatusUnauthorized, httpErr.Code)
}

// 認証成功時に呼ばれるべき次ハンドラ（明示的に失敗するためテスト中に呼ばれないこと前提）
func nextNotCalled(t *testing.T) echo.HandlerFunc {
	return func(c echo.Context) error {
		t.Errorf("next handler should not be called")
		return c.NoContent(http.StatusOK)
	}
}

func TestAuthenticate_NoCookie(t *testing.T) {
	sessionRepo := &testutil.MockSessionRepository{}
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	err, _ := runMiddleware(sessionRepo, req, nextNotCalled(t))
	assertUnauthorized(t, err)
}

func TestAuthenticate_InvalidJWT(t *testing.T) {
	sessionRepo := &testutil.MockSessionRepository{}
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.AddCookie(&http.Cookie{Name: "token", Value: "not.a.valid.jwt"})
	err, _ := runMiddleware(sessionRepo, req, nextNotCalled(t))
	assertUnauthorized(t, err)
}

func TestAuthenticate_ExpiredJWT(t *testing.T) {
	sessionRepo := &testutil.MockSessionRepository{}
	expired := makeJWT(t, 1, "jti-expired", time.Now().Add(-1*time.Hour))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.AddCookie(&http.Cookie{Name: "token", Value: expired})
	err, _ := runMiddleware(sessionRepo, req, nextNotCalled(t))
	assertUnauthorized(t, err)
}

func TestAuthenticate_SessionNotFound(t *testing.T) {
	sessionRepo := &testutil.MockSessionRepository{
		ExistsFn: func(_ context.Context, _ string) (bool, error) { return false, nil },
	}
	valid := makeJWT(t, 1, "jti-gone", time.Now().Add(time.Hour))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.AddCookie(&http.Cookie{Name: "token", Value: valid})
	err, _ := runMiddleware(sessionRepo, req, nextNotCalled(t))
	assertUnauthorized(t, err)
}

func TestAuthenticate_OK(t *testing.T) {
	const (
		wantUserID = 42
		wantJTI    = "jti-valid"
	)
	sessionRepo := &testutil.MockSessionRepository{
		ExistsFn: func(_ context.Context, jti string) (bool, error) {
			assert.Equal(t, wantJTI, jti)
			return true, nil
		},
	}
	valid := makeJWT(t, wantUserID, wantJTI, time.Now().Add(time.Hour))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.AddCookie(&http.Cookie{Name: "token", Value: valid})
	err, rec := runMiddleware(sessionRepo, req, okEchoHandler(t, wantUserID, wantJTI))
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, rec.Code)
}
