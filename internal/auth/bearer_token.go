package auth

import (
	"errors"
	"net/http"
	"strings"
)

func GetBearerToken(headers http.Header) (string, error) {
	authHeader := headers.Get("Authorization")
	token, valid := strings.CutPrefix(authHeader, "Bearer ")
	if !valid {
		return "", errors.New("bearer token must be provided")
	}
	return token, nil
}
