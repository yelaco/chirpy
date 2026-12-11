package main

import (
	"encoding/json/v2"
	"net/http"
	"time"

	"github.com/yelaco/chirpy/internal/auth"
	"github.com/yelaco/chirpy/internal/database"
)

type UsersUpdateRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (cfg *apiConfig) handlerUsersUpdate(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID, valid := getUserID(ctx)
	if !valid {
		respondWithError(w, http.StatusUnauthorized, "invalid user id", nil)
		return
	}

	var req UsersUpdateRequest
	err := json.UnmarshalRead(r.Body, &req)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Something went wrong", err)
		return
	}

	hashedPassword, err := auth.HashPassword(req.Password)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Something went wrong", err)
		return
	}

	user, err := cfg.db.UpdateUser(ctx, database.UpdateUserParams{
		ID:             userID,
		Email:          req.Email,
		HashedPassword: hashedPassword,
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Something went wrong", err)
		return
	}

	resp := UserResponse{
		ID:          user.ID.String(),
		CreatedAt:   user.CreatedAt.Format(time.RFC3339),
		UpdatedAt:   user.UpdatedAt.Format(time.RFC3339),
		Email:       user.Email,
		IsChirpyRed: user.IsChirpyRed,
	}
	respondWithJSON(w, http.StatusOK, resp)
}
