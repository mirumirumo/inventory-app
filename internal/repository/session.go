package repository

import (
	"context"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

type SessionRepository interface {
	Save(ctx context.Context, jti string, userID int, ttl time.Duration) error
	Exists(ctx context.Context, jti string) (bool, error)
	Delete(ctx context.Context, jti string) error
}

type sessionRepository struct {
	rdb *redis.Client
}

func NewSessionRepository(rdb *redis.Client) SessionRepository {
	return &sessionRepository{rdb: rdb}
}

func (r *sessionRepository) Save(ctx context.Context, jti string, userID int, ttl time.Duration) error {
	return r.rdb.Set(ctx, jti, strconv.Itoa(userID), ttl).Err()
}

func (r *sessionRepository) Exists(ctx context.Context, jti string) (bool, error) {
	n, err := r.rdb.Exists(ctx, jti).Result()
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

func (r *sessionRepository) Delete(ctx context.Context, jti string) error {
	return r.rdb.Del(ctx, jti).Err()
}
