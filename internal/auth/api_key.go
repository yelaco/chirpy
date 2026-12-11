package auth

import (
	"errors"
	"net/http"
	"strings"
)

func GetAPIKey(headers http.Header) (string, error) {
	authHeader := headers.Get("Authorization")
	apiKey, valid := strings.CutPrefix(authHeader, "ApiKey ")
	if !valid {
		return "", errors.New("api key must be provided")
	}
	return apiKey, nil
}
