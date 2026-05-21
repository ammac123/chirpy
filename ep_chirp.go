package main

import (
	"chirpy/internal/database"
	"encoding/json"
	"net/http"
	"slices"
	"strings"

	"github.com/google/uuid"
)

func (cfg *apiConfig) handlerChirp(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Body   string    `json:"body"`
		UserID uuid.UUID `json:"user_id"`
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Could not decode parameters", err)
		return
	}

	const maxChirpLen = 140
	if len(params.Body) > maxChirpLen {
		respondWithError(w, http.StatusBadRequest, "Chirp is too long", err)
		return
	}

	filteredBody := profanityFilter(params.Body)
	dbChirp, err := cfg.db.CreateChirp(r.Context(), database.CreateChirpParams{
		Body:   filteredBody,
		UserID: params.UserID,
	})
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Could not create chirp", err)
		return
	}

	chirp := Chirp{
		ID:        dbChirp.ID,
		CreatedAt: dbChirp.CreatedAt,
		UpdatedAt: dbChirp.UpdatedAt,
		Body:      dbChirp.Body,
		UserID:    dbChirp.UserID,
	}
	returnVals, err := json.Marshal(&chirp)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Internal error", err)
		return
	}
	w.WriteHeader(http.StatusCreated)
	w.Write(returnVals)
}

func profanityFilter(r string) string {
	filterWords := []string{"kerfuffle", "sharbert", "fornax"}
	body := strings.Split(r, " ")
	for idx, word := range body {
		if slices.Contains(filterWords, strings.ToLower(word)) {
			body[idx] = "****"
		}
	}
	return strings.Join(body, " ")
}
