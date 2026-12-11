package main

import (
	"database/sql"
	"encoding/json/v2"
	"errors"
	"net/http"
	"time"

	"github.com/yelaco/chirpy/internal/auth"
	"github.com/yelaco/chirpy/internal/database"
)

const (
	accessTokenExpirationTimeInSecond int = 60 * 60
	refreshTokenExpirationTimeInHour  int = 60 * 24
)

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginResponse struct {
	UserResponse
	Token        string `json:"token"`
	RefreshToken string `json:"refresh_token"`
}

func (cfg *apiConfig) handlerLogin(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	err := json.UnmarshalRead(r.Body, &req)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Something went wrong", err)
		return
	}

	ctx := r.Context()
	user, err := cfg.db.GetUserByEmail(ctx, req.Email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			respondWithError(w, http.StatusUnauthorized, "Incorrect email or password", err)
			return
		}
		respondWithError(w, http.StatusInternalServerError, "Something went wrong", err)
		return
	}

	matched, err := auth.CheckPasswordHash(req.Password, user.HashedPassword)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Something went wrong", err)
		return
	}
	if !matched {
		respondWithError(w, http.StatusUnauthorized, "Incorrect email or password", err)
		return
	}

	expiresIn := time.Duration(accessTokenExpirationTimeInSecond) * time.Second
	jwtToken, err := auth.MakeJWT(user.ID, cfg.jwtSecret, expiresIn)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Something went wrong", err)
		return
	}

	refreshToken, err := cfg.db.CreateRefreshToken(ctx, database.CreateRefreshTokenParams{
		Token:     auth.MakeRefreshToken(),
		UserID:    user.ID,
		ExpiresAt: time.Now().UTC().Add(time.Duration(refreshTokenExpirationTimeInHour) * time.Hour),
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Something went wrong", err)
		return
	}

	resp := LoginResponse{
		ID:           user.ID.String(),
		CreatedAt:    user.CreatedAt.Format(time.RFC3339),
		UpdatedAt:    user.UpdatedAt.Format(time.RFC3339),
		Email:        user.Email,
		IsChirpyRed:  user.IsChirpyRed,
		Token:        jwtToken,
		RefreshToken: refreshToken.Token,
	}
	respondWithJSON(w, http.StatusOK, resp)
}
