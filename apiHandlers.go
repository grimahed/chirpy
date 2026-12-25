package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/grimahed/chirpy/internal/auth"
	"github.com/grimahed/chirpy/internal/database"
)

type Chirp struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Body      string    `json:"body"`
	UserID    uuid.UUID `json:"user_id"`
}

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

func (cfg *apiConfig) handlerValidateAndPost(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	type pleaseChirp struct {
		Body   string    `json:"body"`
		UserID uuid.UUID `json:"user_id"`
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

	params := database.CreateChirpParams{
		Body:   newBody,
		UserID: maybe.UserID,
	}
	/*type filteredChirp struct {
		Body string `json:"cleaned_body"`
	}

	chirp := filteredChirp{
		Body: newBody,
	}*/

	chirp, err := cfg.db.CreateChirp(req.Context(), params)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Server Error")
		return
	}

	chirpToPost := Chirp{
		ID:        chirp.ID,
		CreatedAt: chirp.CreatedAt,
		UpdatedAt: chirp.UpdatedAt,
		Body:      chirp.Body,
		UserID:    chirp.UserID,
	}

	respondWithJSON(w, http.StatusCreated, chirpToPost)
}

func (cfg *apiConfig) handlerGetChirp(w http.ResponseWriter, req *http.Request) {
	maybeID := req.PathValue("chirpID")
	chirpID, err := uuid.Parse(maybeID)
	if err != nil {
		log.Printf("%v", err)
		respondWithError(w, http.StatusInternalServerError, "server on fire")
		return
	}

	chirp, err := cfg.db.GetChirp(req.Context(), chirpID)
	if err != nil {
		log.Printf("%v", err)
		respondWithError(w, http.StatusNotFound, "chirp doesn't exist")
		return
	}

	chirpwithJSON := Chirp{
		ID:        chirp.ID,
		CreatedAt: chirp.CreatedAt,
		UpdatedAt: chirp.UpdatedAt,
		Body:      chirp.Body,
		UserID:    chirp.UserID,
	}

	respondWithJSON(w, http.StatusOK, chirpwithJSON)
}

func (cfg *apiConfig) handlerGetChirps(w http.ResponseWriter, req *http.Request) {
	Chirps, err := cfg.db.GetAllChirps(req.Context())
	if err != nil {
		log.Printf("%v", err)
		respondWithError(w, 500, "bird not found, or bird failed flight")
		return
	}

	chirpArray := make([]Chirp, 0, len(Chirps))

	for i := range Chirps {
		chirpGotten := Chirp{
			ID:        Chirps[i].ID,
			CreatedAt: Chirps[i].CreatedAt,
			UpdatedAt: Chirps[i].UpdatedAt,
			Body:      Chirps[i].Body,
			UserID:    Chirps[i].UserID,
		}
		chirpArray = append(chirpArray, chirpGotten)
	}

	respondWithJSON(w, http.StatusOK, chirpArray)
}

func (cfg *apiConfig) handlerCreateUser(w http.ResponseWriter, req *http.Request) {

	dec := json.NewDecoder(req.Body)
	var params struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := dec.Decode(&params); err != nil {
		respondWithError(w, http.StatusBadRequest, "Problem creating user")
		return
	}

	hashPassword, err := auth.HashPassword(params.Password)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "something went wrong")
		return
	}

	uParams := database.CreateUserParams{
		Email:          params.Email,
		HashedPassword: hashPassword,
	}

	userData, err := cfg.db.CreateUser(req.Context(), uParams)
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

func (cfg *apiConfig) handlerLogin(w http.ResponseWriter, req *http.Request) {
	dec := json.NewDecoder(req.Body)
	var param struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := dec.Decode(&param); err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid input")
		return
	}

	userData, err := cfg.db.GetUser(req.Context(), param.Email)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Incorrect email or password")
		return
	}

	isValid, err := auth.CheckPasswordHash(param.Password, userData.HashedPassword)
	if isValid == false || err != nil {
		respondWithError(w, http.StatusUnauthorized, "Incorrect email or password")
		return
	}

	if isValid {
		payload := user{
			ID:        userData.ID,
			CreatedAt: userData.CreatedAt,
			UpdatedAt: userData.UpdatedAt,
			Email:     userData.Email,
		}

		respondWithJSON(w, http.StatusOK, payload)
	}

}
