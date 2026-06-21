package middleware

import (
	"net/http"
	"strconv"

	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
	"github.com/user/inventory-app/internal/repository"
)

const (
	CookieName = "token"
	UserIDKey  = "user_id"
	JTIKey     = "jti"
)

// Authenticate はJWTを検証し、Redisでセッション存在確認を行うEchoミドルウェアを返す
func Authenticate(jwtSecret string, sessionRepo repository.SessionRepository) echo.MiddlewareFunc {
	secret := []byte(jwtSecret)
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			cookie, err := c.Cookie(CookieName)
			if err != nil {
				return echo.NewHTTPError(http.StatusUnauthorized, "unauthorized")
			}
			claims := &jwt.RegisteredClaims{}
			_, err = jwt.ParseWithClaims(cookie.Value, claims,
				func(t *jwt.Token) (any, error) { return secret, nil },
				jwt.WithValidMethods([]string{"HS256"}),
			)
			if err != nil {
				return echo.NewHTTPError(http.StatusUnauthorized, "unauthorized")
			}
			userID, err := strconv.Atoi(claims.Subject)
			if err != nil {
				return echo.NewHTTPError(http.StatusUnauthorized, "unauthorized")
			}
			ok, err := sessionRepo.Exists(c.Request().Context(), claims.ID)
			if err != nil || !ok {
				return echo.NewHTTPError(http.StatusUnauthorized, "unauthorized")
			}
			c.Set(UserIDKey, userID)
			c.Set(JTIKey, claims.ID)
			return next(c)
		}
	}
}

// UserIDFromEcho はechoコンテキストからuserIDを取得する
func UserIDFromEcho(c echo.Context) (int, bool) {
	id, ok := c.Get(UserIDKey).(int)
	return id, ok
}

// JTIFromEcho はechoコンテキストからJTIを取得する
func JTIFromEcho(c echo.Context) (string, bool) {
	jti, ok := c.Get(JTIKey).(string)
	return jti, ok
}
