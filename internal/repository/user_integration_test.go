//go:build integration

package repository_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/user/inventory-app/internal/model"
	"github.com/user/inventory-app/internal/repository"
	"github.com/user/inventory-app/internal/testutil"
)

func TestUserRepository_Create_OK(t *testing.T) {
	testutil.TruncateAll(t, testDB)
	repo := repository.NewUserRepository(testDB)

	user := &model.User{Email: "alice@example.com", PasswordHash: "hashed"}
	require.NoError(t, repo.Create(context.Background(), user))
	assert.NotZero(t, user.ID)
	assert.False(t, user.CreatedAt.IsZero())
}

func TestUserRepository_Create_DuplicateEmail(t *testing.T) {
	testutil.TruncateAll(t, testDB)
	repo := repository.NewUserRepository(testDB)

	user := &model.User{Email: "bob@example.com", PasswordHash: "hashed"}
	require.NoError(t, repo.Create(context.Background(), user))

	dup := &model.User{Email: "bob@example.com", PasswordHash: "other"}
	err := repo.Create(context.Background(), dup)
	assert.True(t, errors.Is(err, model.ErrEmailAlreadyUsed))
}

func TestUserRepository_FindByEmail_OK(t *testing.T) {
	testutil.TruncateAll(t, testDB)
	repo := repository.NewUserRepository(testDB)

	user := &model.User{Email: "carol@example.com", PasswordHash: "hashed-pw"}
	require.NoError(t, repo.Create(context.Background(), user))

	got, err := repo.FindByEmail(context.Background(), "carol@example.com")
	require.NoError(t, err)
	assert.Equal(t, user.ID, got.ID)
	assert.Equal(t, "hashed-pw", got.PasswordHash)
}

func TestUserRepository_FindByEmail_NotFound(t *testing.T) {
	testutil.TruncateAll(t, testDB)
	repo := repository.NewUserRepository(testDB)

	_, err := repo.FindByEmail(context.Background(), "nobody@example.com")
	assert.True(t, errors.Is(err, model.ErrNotFound))
}
