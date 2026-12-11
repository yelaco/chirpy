package main

import (
	"database/sql"
	"encoding/json/v2"
	"errors"
	"net/http"

	"github.com/google/uuid"
)

const userUpgradedEvent string = "user.upgraded"

type PaymentWebhookEvent struct {
	Event string `json:"event"`
	Data  struct {
		UserID string `json:"user_id"`
	} `json:"data"`
}

func (cfg *apiConfig) handlerPolkaWebhook(w http.ResponseWriter, r *http.Request) {
	var event PaymentWebhookEvent
	err := json.UnmarshalRead(r.Body, &event)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Something went wrong", err)
		return
	}

	if event.Event != userUpgradedEvent {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	userID, err := uuid.Parse(event.Data.UserID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Something went wrong", err)
		return
	}

	ctx := r.Context()
	_, err = cfg.db.UpgradeUserToChirpyRed(ctx, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			respondWithError(w, http.StatusNotFound, "user not found", err)
			return
		}
		respondWithError(w, http.StatusInternalServerError, "Something went wrong", err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
