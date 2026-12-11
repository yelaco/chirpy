package main

import (
	"encoding/json/v2"
	"net/http"
	"strings"
	"time"

	"github.com/yelaco/chirpy/internal/database"
)

type ChirpResponse struct {
	ID        string `json:"id"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
	Body      string `json:"body"`
	UserID    string `json:"user_id"`
}

type ChirpsCreateRequest struct {
	Body string `json:"body"`
}

func (cfg *apiConfig) handlerChirpsCreate(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID, valid := getUserID(ctx)
	if !valid {
		respondWithError(w, http.StatusBadRequest, "Invalid user id", nil)
		return
	}

	var req ChirpsCreateRequest
	err := json.UnmarshalRead(r.Body, &req)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Something went wrong", err)
		return
	}

	if len(req.Body) > 140 {
		respondWithError(w, http.StatusBadRequest, "Chirp is too long", nil)
		return
	}

	badWords := []string{"kerfuffle", "sharbert", "fornax"}

	chirp, err := cfg.db.CreateChirp(ctx, database.CreateChirpParams{
		Body:   censorBadWords(req.Body, badWords),
		UserID: userID,
	})
	if err != nil {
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
	respondWithJSON(w, http.StatusCreated, resp)
}

func censorBadWords(text string, badWords []string) string {
	words := strings.Split(text, " ")
	for i, word := range words {
		lowerWord := strings.ToLower(word)
		for _, badWord := range badWords {
			idx := strings.Index(lowerWord, badWord)
			if idx >= 0 {
				newWord := word[:idx] + "****" + word[idx+len(badWord):]
				words[i] = newWord
			}
		}
	}

	return strings.Join(words, " ")
}
