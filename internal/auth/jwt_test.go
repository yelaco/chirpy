package auth_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/yelaco/chirpy/internal/auth"
)

func TestJWT(t *testing.T) {
	userID := uuid.New()
	secret := "test-secret"

	tests := []struct {
		name           string
		expiresIn      time.Duration
		validateSecret string
		wantErr        bool
	}{
		{
			name:           "valid token",
			expiresIn:      time.Hour,
			validateSecret: secret,
			wantErr:        false,
		},
		{
			name:           "wrong secret",
			expiresIn:      time.Hour,
			validateSecret: "wrong-secret",
			wantErr:        true,
		},
		{
			name:           "expired token",
			expiresIn:      -time.Minute,
			validateSecret: secret,
			wantErr:        true,
		},
		{
			name:           "expired within leeway",
			expiresIn:      -time.Second,
			validateSecret: secret,
			wantErr:        false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			token, err := auth.MakeJWT(
				userID,
				secret,
				tc.expiresIn,
			)
			if err != nil {
				t.Fatalf("MakeJWT() failed: %v", err)
			}

			got, err := auth.ValidateJWT(
				token,
				tc.validateSecret,
			)

			if tc.wantErr {
				if err == nil {
					t.Fatal("expected validation error")
				}
				return
			}

			if err != nil {
				t.Fatalf("ValidateJWT() failed: %v", err)
			}

			if got != userID {
				t.Errorf("got %v, want %v", got, userID)
			}
		})
	}
}
