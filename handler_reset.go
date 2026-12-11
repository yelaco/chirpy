package main

import "net/http"

func (cfg *apiConfig) handlerReset(w http.ResponseWriter, r *http.Request) {
	if cfg.platform != "dev" {
		respondWithError(w, http.StatusForbidden, "", nil)
		return
	}

	cfg.fileserverHits.Store(0)

	ctx := r.Context()
	err := cfg.db.DeleteAllUsers(ctx)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Something went wrong", err)
		return
	}

	respondWithJSON(w, http.StatusOK, http.StatusText(http.StatusOK))
}
