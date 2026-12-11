package main

import (
	"net/http"

	"github.com/yelaco/chirpy/internal/auth"
)

func (cfg *apiConfig) middlewareAuthAPIKey(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, err := auth.GetAPIKey(r.Header)
		if err != nil {
			respondWithError(w, http.StatusUnauthorized, "invalid authorization header", err)
			return
		}

		next.ServeHTTP(w, r)
	})
}
