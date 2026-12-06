package service

import (
	"context"
	"errors"
	"net/mail"
	"strings"

	"github.com/Mikee01-dev/kasirku-backend/app/model"
	"golang.org/x/crypto/bcrypt"
)

type authService struct {
	repo   model.AuthRepository
	tokens model.TokenAuthenticator
}

func NewAuthService(repo model.AuthRepository, tokens model.TokenAuthenticator) model.AuthService {
	return &authService{repo: repo, tokens: tokens}
}

func (s *authService) Register(ctx context.Context, name, email, password string) (*model.TokenPair, error) {
	name = strings.TrimSpace(name)
	email = normalizeEmail(email)
	if name == "" || !validEmail(email) || len(password) < 8 {
		return nil, model.ErrInvalidAuthInput
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, model.ErrInvalidAuthInput
	}
	user := &model.User{
		Name:         name,
		Email:        email,
		PasswordHash: string(passwordHash),
		Role:         model.RoleCashier,
	}
	if err := s.repo.CreateUser(ctx, user); err != nil {
		return nil, err
	}
	return s.createTokenPair(ctx, user)
}

func (s *authService) Login(ctx context.Context, email, password string) (*model.TokenPair, error) {
	user, err := s.repo.FindUserByEmail(ctx, normalizeEmail(email))
	if err != nil {
		if errors.Is(err, model.ErrUserNotFound) {
			return nil, model.ErrInvalidCredentials
		}
		return nil, err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, model.ErrInvalidCredentials
	}
	return s.createTokenPair(ctx, user)
}

func (s *authService) Refresh(ctx context.Context, refreshToken string) (*model.TokenPair, error) {
	identity, err := s.tokens.ParseRefreshToken(refreshToken)
	if err != nil {
		return nil, model.ErrInvalidToken
	}
	user, err := s.repo.FindUserByID(ctx, identity.UserID)
	if err != nil {
		return nil, err
	}
	accessToken, nextRefreshToken, expiresIn, refreshExpiresAt, err := s.tokens.Issue(user.ID, user.Role)
	if err != nil {
		return nil, err
	}
	rotatedUserID, err := s.repo.RotateRefreshToken(
		ctx,
		s.tokens.HashToken(refreshToken),
		s.tokens.HashToken(nextRefreshToken),
		refreshExpiresAt,
	)
	if err != nil {
		return nil, err
	}
	if rotatedUserID != user.ID {
		return nil, model.ErrInvalidToken
	}
	return &model.TokenPair{
		AccessToken:  accessToken,
		RefreshToken: nextRefreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    expiresIn,
		User:         *user,
	}, nil
}

func (s *authService) Logout(ctx context.Context, refreshToken string) error {
	if _, err := s.tokens.ParseRefreshToken(refreshToken); err != nil {
		return model.ErrInvalidToken
	}
	return s.repo.RevokeRefreshToken(ctx, s.tokens.HashToken(refreshToken))
}

func (s *authService) createTokenPair(ctx context.Context, user *model.User) (*model.TokenPair, error) {
	accessToken, refreshToken, expiresIn, refreshExpiresAt, err := s.tokens.Issue(user.ID, user.Role)
	if err != nil {
		return nil, err
	}
	if err := s.repo.SaveRefreshToken(ctx, user.ID, s.tokens.HashToken(refreshToken), refreshExpiresAt); err != nil {
		return nil, err
	}
	return &model.TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    expiresIn,
		User:         *user,
	}, nil
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func validEmail(email string) bool {
	parsed, err := mail.ParseAddress(email)
	return err == nil && parsed.Address == email
}
