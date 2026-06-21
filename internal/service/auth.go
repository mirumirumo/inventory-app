package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"github.com/user/inventory-app/internal/model"
	"github.com/user/inventory-app/internal/repository"
)

const (
	tokenTTL   = 24 * time.Hour
	bcryptCost = 12
)

type AuthService interface {
	Register(ctx context.Context, email, password string) (*model.User, error)
	Login(ctx context.Context, email, password string) (tokenString string, jti string, err error)
	Logout(ctx context.Context, jti string) error
}

type authService struct {
	repo        repository.UserRepository
	sessionRepo repository.SessionRepository
	jwtSecret   []byte
}

func NewAuthService(
	repo repository.UserRepository,
	sessionRepo repository.SessionRepository,
	jwtSecret string,
) AuthService {
	return &authService{repo: repo, sessionRepo: sessionRepo, jwtSecret: []byte(jwtSecret)}
}

func (s *authService) Register(ctx context.Context, email, password string) (*model.User, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
	if err != nil {
		return nil, err
	}
	user := &model.User{
		Email:        email,
		PasswordHash: string(hash),
	}
	if err := s.repo.Create(ctx, user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *authService) Login(ctx context.Context, email, password string) (string, string, error) {
	user, err := s.repo.FindByEmail(ctx, email)
	if errors.Is(err, model.ErrNotFound) {
		return "", "", model.ErrInvalidCredentials
	}
	if err != nil {
		return "", "", err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return "", "", model.ErrInvalidCredentials
	}
	jti, err := newJTI()
	if err != nil {
		return "", "", err
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		ID:        jti,
		Subject:   strconv.Itoa(user.ID),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(tokenTTL)),
	})
	tokenString, err := token.SignedString(s.jwtSecret)
	if err != nil {
		return "", "", err
	}
	if err := s.sessionRepo.Save(ctx, jti, user.ID, tokenTTL); err != nil {
		return "", "", err
	}
	return tokenString, jti, nil
}

func (s *authService) Logout(ctx context.Context, jti string) error {
	return s.sessionRepo.Delete(ctx, jti)
}

func newJTI() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
