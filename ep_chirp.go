package main

import (
	"chirpy/internal/database"
	"encoding/json"
	"net/http"
	"slices"
	"sort"
	"strings"

	"github.com/google/uuid"
)

func (cfg *apiConfig) handlerChirpCreate(w http.ResponseWriter, r *http.Request, userID uuid.UUID) {
	type parameters struct {
		Body string `json:"body"`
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
		UserID: userID,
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

func (cfg *apiConfig) handlerChirpGetAll(w http.ResponseWriter, r *http.Request) {
	queryParams := &struct {
		AuthorIDVal string
		SortVal     string
	}{
		AuthorIDVal: r.URL.Query().Get("author_id"),
		SortVal:     "asc",
	}
	if r.URL.Query().Get("sort") == "desc" {
		queryParams.SortVal = "desc"
	}

	var authorUUID uuid.NullUUID
	authorId, err := uuid.Parse(queryParams.AuthorIDVal)
	if err != nil {
		authorUUID = uuid.NullUUID{UUID: uuid.Nil, Valid: false}
	} else {
		authorUUID = uuid.NullUUID{UUID: authorId, Valid: true}
	}

	dbChirps, err := cfg.db.GetAllChirps(r.Context(), authorUUID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Could not retreive chirps", err)
		return
	}
	chirps := []Chirp{}
	for _, row := range dbChirps {
		chirps = append(chirps, Chirp{
			ID:        row.ID,
			CreatedAt: row.CreatedAt,
			UpdatedAt: row.UpdatedAt,
			Body:      row.Body,
			UserID:    row.UserID,
		})
	}
	if queryParams.SortVal == "desc" {
		sort.Slice(chirps, func(i, j int) bool { return chirps[i].CreatedAt.After(chirps[j].CreatedAt) })
	}
	returnVals, err := json.Marshal(&chirps)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Internal error", err)
		return
	}
	w.WriteHeader(http.StatusOK)
	w.Write(returnVals)
}

func (cfg *apiConfig) handlerChirpGetOne(w http.ResponseWriter, r *http.Request) {

	chirpID, err := uuid.Parse(r.PathValue("chirpID"))
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid request", err)
		return
	}
	dbChirp, err := cfg.db.GetChirp(r.Context(), chirpID)
	if err != nil {
		http.NotFound(w, r)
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
		respondWithError(w, http.StatusInternalServerError, "bad chirp", err)
		return
	}
	w.WriteHeader(http.StatusOK)
	w.Write(returnVals)
}

func (cfg *apiConfig) handlerChirpDelete(w http.ResponseWriter, r *http.Request, user uuid.UUID) {
	chirpID, err := uuid.Parse(r.PathValue("chirpID"))
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	chirp, err := cfg.db.GetChirp(r.Context(), chirpID)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	if chirp.UserID != user {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	err = cfg.db.DeleteChirp(r.Context(), database.DeleteChirpParams{
		ID:     chirpID,
		UserID: user,
	})
	if err != nil {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	w.WriteHeader(http.StatusNoContent)

}
