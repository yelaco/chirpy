package main

import (
	"database/sql"
	"errors"
	"net/http"

	"github.com/google/uuid"
	"github.com/yelaco/chirpy/internal/database"
)

func (cfg *apiConfig) handlerChirpsDelete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID, valid := getUserID(ctx)
	if !valid {
		respondWithError(w, http.StatusUnauthorized, "invalid user id", nil)
		return
	}

	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid chirp id", err)
		return
	}

	isAuthor, err := cfg.db.IsChirpAuthor(ctx, database.IsChirpAuthorParams{
		ID:     id,
		UserID: userID,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			respondWithError(w, http.StatusNotFound, "Couldn't get chirp", err)
			return
		}
		respondWithError(w, http.StatusInternalServerError, "Something went wrong", err)
		return
	}
	if !isAuthor {
		respondWithError(w, http.StatusForbidden, "unauthorized action", nil)
		return
	}

	err = cfg.db.DeleteChirpByID(ctx, id)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Something went wrong", err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
