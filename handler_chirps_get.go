package main

import (
	"database/sql"
	"errors"
	"net/http"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/yelaco/chirpy/internal/database"
)

func (cfg *apiConfig) handlerChirpsList(w http.ResponseWriter, r *http.Request) {
	authorID, err := authorIDFromRequest(r)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid author id", err)
		return
	}

	sort := sortFromRequest(r)

	ctx := r.Context()
	var chirps []database.Chirp
	if authorID == uuid.Nil {
		chirps, err = cfg.db.GetAllChirps(ctx)
	} else {
		chirps, err = cfg.db.GetChirpsByUserID(ctx, authorID)
	}
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Something went wrong", err)
		return
	}

	slices.SortFunc(chirps, func(a database.Chirp, b database.Chirp) int {
		if sort == "desc" {
			return int(b.CreatedAt.Sub(a.CreatedAt))
		}
		return int(a.CreatedAt.Sub(b.CreatedAt))
	})

	resp := make([]ChirpResponse, 0, len(chirps))
	for _, chirp := range chirps {
		resp = append(resp, ChirpResponse{
			ID:        chirp.ID.String(),
			CreatedAt: chirp.CreatedAt.Format(time.RFC3339),
			UpdatedAt: chirp.UpdatedAt.Format(time.RFC3339),
			Body:      chirp.Body,
			UserID:    chirp.UserID.String(),
		})
	}
	respondWithJSON(w, http.StatusOK, resp)
}

func authorIDFromRequest(r *http.Request) (uuid.UUID, error) {
	authorIDString := r.URL.Query().Get("author_id")
	if authorIDString == "" {
		return uuid.Nil, nil
	}
	authorID, err := uuid.Parse(authorIDString)
	if err != nil {
		return uuid.Nil, err
	}
	return authorID, nil
}

func sortFromRequest(r *http.Request) string {
	sort := r.URL.Query().Get("sort")
	if sort != "asc" && sort != "desc" {
		return "asc"
	}
	return sort
}

func (cfg *apiConfig) handlerChirpsGetOne(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Couldn't get chirp", err)
		return
	}

	ctx := r.Context()
	chirp, err := cfg.db.GetChirpByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			respondWithError(w, http.StatusNotFound, "Couldn't get chirp", err)
			return
		}
		respondWithError(w, http.StatusInternalServerError, "Something went wrong", err)
		return
	}

	resp := ChirpResponse{
		ID:        chirp.ID.String(),
		CreatedAt: chirp.CreatedAt.Format(time.RFC3339),
		UpdatedAt: chirp.UpdatedAt.Format(time.RFC3339),
		Body:      chirp.Body,
		UserID:    chirp.UserID.String(),
	}
	respondWithJSON(w, http.StatusOK, resp)
}
