package auth_test

import (
	"net/http"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/yelaco/chirpy/internal/auth"
)

func TestGetBearerToken(t *testing.T) {
	tests := []struct {
		name       string
		authHeader string
		want       string
		wantErr    bool
	}{
		{
			name:       "valid token",
			authHeader: "Bearer thisisatoken",
			want:       "thisisatoken",
			wantErr:    false,
		},
		{
			name:       "no Bearer prefix",
			authHeader: "thisisatoken",
			want:       "",
			wantErr:    true,
		},
		{
			name:       "invalid Bearer prefix",
			authHeader: "Bearerthisisatoken",
			want:       "",
			wantErr:    true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			headers := http.Header{}
			headers.Set("Authorization", tc.authHeader)

			token, err := auth.GetBearerToken(headers)

			if tc.wantErr {
				if err == nil {
					t.Fatal("expected error")
				}
				return
			}

			if err != nil {
				t.Fatalf("GetBearerToken() failed: %v", err)
			}

			diff := cmp.Diff(tc.want, token)
			if diff != "" {
				t.Fatal(diff)
			}
		})
	}
}
