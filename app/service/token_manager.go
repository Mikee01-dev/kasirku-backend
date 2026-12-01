package service

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Mikee01-dev/kasirku-backend/app/model"
	"github.com/golang-jwt/jwt/v5"
)

const tokenIssuer = "kasirku"

type tokenClaims struct {
	Role string `json:"role"`
	Type string `json:"type"`
	jwt.RegisteredClaims
}

type TokenManager struct {
	secret     []byte
	accessTTL  time.Duration
	refreshTTL time.Duration
}

func NewTokenManager(secret string, accessTTL, refreshTTL time.Duration) (*TokenManager, error) {
	secret = strings.TrimSpace(secret)
	if len(secret) < 32 {
		return nil, errors.New("JWT_SECRET must contain at least 32 bytes")
	}
	if accessTTL < time.Second || refreshTTL <= accessTTL {
		return nil, errors.New("JWT refresh lifetime must be longer than a positive access lifetime")
	}
	return &TokenManager{secret: []byte(secret), accessTTL: accessTTL, refreshTTL: refreshTTL}, nil
}

func (m *TokenManager) Issue(userID int64, role string) (string, string, int64, time.Time, error) {
	if userID <= 0 || (role != model.RoleAdmin && role != model.RoleCashier) {
		return "", "", 0, time.Time{}, errors.New("cannot issue token for invalid user identity")
	}
	now := time.Now()
	accessExpiry := now.Add(m.accessTTL)
	refreshExpiry := now.Add(m.refreshTTL)

	accessToken, err := m.sign(userID, role, "access", accessExpiry)
	if err != nil {
		return "", "", 0, time.Time{}, err
	}
	refreshToken, err := m.sign(userID, role, "refresh", refreshExpiry)
	if err != nil {
		return "", "", 0, time.Time{}, err
	}
	return accessToken, refreshToken, int64(m.accessTTL.Seconds()), refreshExpiry, nil
}

func (m *TokenManager) ParseAccessToken(token string) (model.Identity, error) {
	return m.parse(token, "access")
}

func (m *TokenManager) ParseRefreshToken(token string) (model.Identity, error) {
	return m.parse(token, "refresh")
}

func (m *TokenManager) HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func (m *TokenManager) sign(userID int64, role, tokenType string, expiresAt time.Time) (string, error) {
	id := make([]byte, 16)
	if _, err := rand.Read(id); err != nil {
		return "", fmt.Errorf("generate token ID: %w", err)
	}
	claims := tokenClaims{
		Role: role,
		Type: tokenType,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    tokenIssuer,
			Subject:   strconv.FormatInt(userID, 10),
			ID:        hex.EncodeToString(id),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(m.secret)
}

func (m *TokenManager) parse(token, expectedType string) (model.Identity, error) {
	claims := &tokenClaims{}
	parsed, err := jwt.ParseWithClaims(token, claims, func(token *jwt.Token) (any, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, errors.New("unexpected JWT signing algorithm")
		}
		return m.secret, nil
	}, jwt.WithIssuer(tokenIssuer))
	if err != nil || !parsed.Valid || claims.Type != expectedType {
		return model.Identity{}, model.ErrInvalidToken
	}
	userID, err := strconv.ParseInt(claims.Subject, 10, 64)
	if err != nil || userID <= 0 || (claims.Role != model.RoleAdmin && claims.Role != model.RoleCashier) {
		return model.Identity{}, model.ErrInvalidToken
	}
	return model.Identity{UserID: userID, Role: claims.Role}, nil
}
