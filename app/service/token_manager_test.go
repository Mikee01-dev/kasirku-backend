package service

import (
	"testing"
	"time"

	"github.com/Mikee01-dev/kasirku-backend/app/model"
)

func TestTokenManagerIssueAndValidateTokenTypes(t *testing.T) {
	manager, err := NewTokenManager("0123456789abcdef0123456789abcdef", 15*time.Minute, 7*24*time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	access, refresh, _, _, err := manager.Issue(42, model.RoleCashier)
	if err != nil {
		t.Fatal(err)
	}
	identity, err := manager.ParseAccessToken(access)
	if err != nil {
		t.Fatalf("ParseAccessToken() error = %v", err)
	}
	if identity.UserID != 42 || identity.Role != model.RoleCashier {
		t.Fatalf("ParseAccessToken() identity = %+v", identity)
	}
	if _, err := manager.ParseRefreshToken(access); err == nil {
		t.Fatal("ParseRefreshToken() accepted an access token")
	}
	if _, err := manager.ParseAccessToken(refresh); err == nil {
		t.Fatal("ParseAccessToken() accepted a refresh token")
	}
}

func TestNewTokenManagerRejectsWeakConfiguration(t *testing.T) {
	tests := []struct {
		name       string
		secret     string
		accessTTL  time.Duration
		refreshTTL time.Duration
	}{
		{name: "short secret", secret: "too-short", accessTTL: time.Minute, refreshTTL: time.Hour},
		{name: "nonpositive access lifetime", secret: "0123456789abcdef0123456789abcdef", accessTTL: 0, refreshTTL: time.Hour},
		{name: "refresh lifetime not longer", secret: "0123456789abcdef0123456789abcdef", accessTTL: time.Hour, refreshTTL: time.Hour},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := NewTokenManager(tt.secret, tt.accessTTL, tt.refreshTTL); err == nil {
				t.Fatal("NewTokenManager() expected an error")
			}
		})
	}
}
