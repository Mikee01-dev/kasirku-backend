package service

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Mikee01-dev/kasirku-backend/app/model"
)

type memoryAuthRepository struct {
	users   map[int64]*model.User
	byEmail map[string]int64
	refresh map[string]int64
	nextID  int64
}

func newMemoryAuthRepository() *memoryAuthRepository {
	return &memoryAuthRepository{
		users:   make(map[int64]*model.User),
		byEmail: make(map[string]int64),
		refresh: make(map[string]int64),
		nextID:  1,
	}
}

func (r *memoryAuthRepository) CreateUser(_ context.Context, user *model.User) error {
	if _, exists := r.byEmail[user.Email]; exists {
		return model.ErrEmailAlreadyExists
	}
	user.ID = r.nextID
	user.CreatedAt = time.Now()
	r.nextID++
	copy := *user
	r.users[user.ID] = &copy
	r.byEmail[user.Email] = user.ID
	return nil
}

func (r *memoryAuthRepository) FindUserByEmail(_ context.Context, email string) (*model.User, error) {
	id, exists := r.byEmail[email]
	if !exists {
		return nil, model.ErrUserNotFound
	}
	user := *r.users[id]
	return &user, nil
}

func (r *memoryAuthRepository) FindUserByID(_ context.Context, id int64) (*model.User, error) {
	user, exists := r.users[id]
	if !exists {
		return nil, model.ErrUserNotFound
	}
	copy := *user
	return &copy, nil
}

func (r *memoryAuthRepository) SaveRefreshToken(_ context.Context, userID int64, tokenHash string, _ time.Time) error {
	r.refresh[tokenHash] = userID
	return nil
}

func (r *memoryAuthRepository) RotateRefreshToken(_ context.Context, oldHash, newHash string, _ time.Time) (int64, error) {
	userID, exists := r.refresh[oldHash]
	if !exists {
		return 0, model.ErrInvalidToken
	}
	delete(r.refresh, oldHash)
	r.refresh[newHash] = userID
	return userID, nil
}

func (r *memoryAuthRepository) RevokeRefreshToken(_ context.Context, tokenHash string) error {
	delete(r.refresh, tokenHash)
	return nil
}

func TestAuthServiceRegisterAndRotateRefreshToken(t *testing.T) {
	ctx := context.Background()
	repo := newMemoryAuthRepository()
	tokens, err := NewTokenManager("0123456789abcdef0123456789abcdef", 15*time.Minute, 7*24*time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	auth := NewAuthService(repo, tokens)

	pair, err := auth.Register(ctx, " Rafael ", "RAFAEL@example.com", "password-kuat")
	if err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	userJSON, err := json.Marshal(pair.User)
	if err != nil {
		t.Fatal(err)
	}
	if pair.User.Role != model.RoleCashier || strings.Contains(string(userJSON), "password_hash") {
		t.Fatalf("Register() returned unsafe user data or role: %s", userJSON)
	}
	storedUser := repo.users[pair.User.ID]
	if storedUser.PasswordHash == "" || storedUser.PasswordHash == "password-kuat" {
		t.Fatal("Register() did not store a password hash")
	}

	refreshed, err := auth.Refresh(ctx, pair.RefreshToken)
	if err != nil {
		t.Fatalf("Refresh() error = %v", err)
	}
	if refreshed.RefreshToken == pair.RefreshToken {
		t.Fatal("Refresh() did not rotate the refresh token")
	}
	if _, err := auth.Refresh(ctx, pair.RefreshToken); !errors.Is(err, model.ErrInvalidToken) {
		t.Fatalf("Refresh() replay error = %v, want ErrInvalidToken", err)
	}
}

func TestAuthServiceRejectsInvalidCredentialsAndRegistration(t *testing.T) {
	ctx := context.Background()
	repo := newMemoryAuthRepository()
	tokens, err := NewTokenManager("0123456789abcdef0123456789abcdef", time.Minute, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	auth := NewAuthService(repo, tokens)

	if _, err := auth.Register(ctx, "Name", "not-an-email", "password-kuat"); !errors.Is(err, model.ErrInvalidAuthInput) {
		t.Fatalf("Register() error = %v, want ErrInvalidAuthInput", err)
	}
	if _, err := auth.Login(ctx, "missing@example.com", "password-kuat"); !errors.Is(err, model.ErrInvalidCredentials) {
		t.Fatalf("Login() error = %v, want ErrInvalidCredentials", err)
	}
}
