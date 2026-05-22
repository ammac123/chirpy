package main

import (
	"chirpy/internal/auth"
	"net/http"

	"github.com/google/uuid"
)

func (cfg *apiConfig) middlewareAuthentication(f func(w http.ResponseWriter, r *http.Request, user uuid.UUID)) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID, err := cfg.getUserId(r)
		if err != nil {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		f(w, r, userID)
	})
}

func (cfg *apiConfig) getUserId(r *http.Request) (uuid.UUID, error) {
	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		return uuid.UUID{}, err
	}
	return auth.ValidateJWT(token, cfg.jwtSecret)
}

func (cfg *apiConfig) middlewareAPIAuthentication(f func(w http.ResponseWriter, r *http.Request)) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		apiKey, err := auth.GetAPIKey(r.Header)
		if err != nil || apiKey != cfg.polkaKey {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		f(w, r)
	})
}
