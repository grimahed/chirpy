package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
)

func respondWithJSON(w http.ResponseWriter, statusCode int, payload interface{}) {
	b, err := json.Marshal(payload)
	if err != nil {
		log.Println(err)
		w.WriteHeader(500)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	w.Write(b)
}

func respondWithError(w http.ResponseWriter, statusCode int, msg string) {
	type errorResponse struct {
		Error string `json:"error"`
	}

	payload := errorResponse{
		Error: msg,
	}

	respondWithJSON(w, statusCode, payload)
}

func naughtyWordFilterer(chirp string) string {

	separatedChirp := strings.Split(chirp, " ")

	for i, word := range separatedChirp {
		lowercasedword := strings.ToLower(word)
		if lowercasedword == "kerfuffle" || lowercasedword == "sharbert" || lowercasedword == "fornax" {
			separatedChirp[i] = "****"
		}
	}

	filteredChirp := strings.Join(separatedChirp, " ")

	return filteredChirp
}
func (cfg *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cfg.fileserverHits.Add(1)
		next.ServeHTTP(w, r)
	})
}

func (cfg *apiConfig) handlerMetrics(w http.ResponseWriter, req *http.Request) {
	stringToRead := fmt.Sprintf(
		"<h1> Welcome, Chirpy Admin</h1> <p>Chirpy has been visited %d times!</p>", cfg.fileserverHits.Load())
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(stringToRead))
}

func (cfg *apiConfig) handlerReset(w http.ResponseWriter, req *http.Request) {
	if cfg.pf != "dev" {
		respondWithError(w, http.StatusForbidden, "No touchy")
		return
	}
	cfg.fileserverHits.Swap(0)
	if err := cfg.db.DeleteUsers(req.Context()); err != nil {
		log.Printf("%v", err)
		respondWithError(w, 500, "dabadeedabadie")
	}
	w.WriteHeader(http.StatusOK)
}

func (cfg *apiConfig) handlerValidate(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	type pleaseChirp struct {
		Body string `json:"body"`
	}

	maybe := pleaseChirp{}
	dec := json.NewDecoder(req.Body)

	if err := dec.Decode(&maybe); err != nil {
		respondWithError(w, http.StatusBadRequest, "No")
		return
	}

	if len(maybe.Body) > 140 {
		respondWithError(w, 400, "Chirp is too long")
		return
	}

	newBody := naughtyWordFilterer(maybe.Body)

	type thisIsObnoxious struct {
		Body string `json:"cleaned_body"`
	}

	seriouslyWhy := thisIsObnoxious{
		Body: newBody,
	}

	respondWithJSON(w, 200, seriouslyWhy)
}

func (cfg *apiConfig) handlerCreateUser(w http.ResponseWriter, req *http.Request) {

	dec := json.NewDecoder(req.Body)
	var params struct {
		Email string `json:"email"`
	}

	if err := dec.Decode(&params); err != nil {
		respondWithError(w, http.StatusBadRequest, "Problem creating user")
		return
	}

	userData, err := cfg.db.CreateUser(req.Context(), params.Email)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Problem creating user")
		return
	}

	payload := user{
		ID:        userData.ID,
		CreatedAt: userData.CreatedAt,
		UpdatedAt: userData.UpdatedAt,
		Email:     userData.Email,
	}

	respondWithJSON(w, http.StatusCreated, payload)
}
