package model

import (
	"context"
	"errors"
	"time"
)

const (
	RoleAdmin   = "admin"
	RoleCashier = "kasir"
)

var (
	ErrInvalidAuthInput   = errors.New("invalid authentication input")
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrInvalidToken       = errors.New("invalid token")
	ErrEmailAlreadyExists = errors.New("email already exists")
	ErrUserNotFound       = errors.New("user not found")
)

type User struct {
	ID           int64     `json:"id"`
	Name         string    `json:"name"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	Role         string    `json:"role"`
	CreatedAt    time.Time `json:"created_at"`
}

type Identity struct {
	UserID int64
	Role   string
}

type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int64  `json:"expires_in"`
	User         User   `json:"user"`
}

type AuthRepository interface {
	CreateUser(ctx context.Context, user *User) error
	FindUserByEmail(ctx context.Context, email string) (*User, error)
	FindUserByID(ctx context.Context, id int64) (*User, error)
	SaveRefreshToken(ctx context.Context, userID int64, tokenHash string, expiresAt time.Time) error
	RotateRefreshToken(ctx context.Context, oldHash, newHash string, expiresAt time.Time) (int64, error)
	RevokeRefreshToken(ctx context.Context, tokenHash string) error
}

type TokenAuthenticator interface {
	Issue(userID int64, role string) (accessToken, refreshToken string, expiresIn int64, refreshExpiresAt time.Time, err error)
	ParseAccessToken(token string) (Identity, error)
	ParseRefreshToken(token string) (Identity, error)
	HashToken(token string) string
}

type AuthService interface {
	Register(ctx context.Context, name, email, password string) (*TokenPair, error)
	Login(ctx context.Context, email, password string) (*TokenPair, error)
	Refresh(ctx context.Context, refreshToken string) (*TokenPair, error)
	Logout(ctx context.Context, refreshToken string) error
}
