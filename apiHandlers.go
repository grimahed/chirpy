package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sort"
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
		Body  string `json:"body"`
		Email string `json:"email"`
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

	token, err := auth.GetBearerToken(req.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Not authorized for use")
		return
	}

	parsedID, err := auth.ValidateJWT(token, cfg.scrt)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Not authorized for use")
		return
	}

	newBody := naughtyWordFilterer(maybe.Body)

	params := database.CreateChirpParams{
		Body:   newBody,
		UserID: parsedID,
	}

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
	idString := req.URL.Query().Get("author_id")
	sortParam := req.URL.Query().Get("sort")

	if idString != "" {

		authorID, err := uuid.Parse(idString)
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, "Unable to parse ID, or ID is invalid")
			return
		}
		usersChirps, err := cfg.db.GetAllChirpsFromUser(req.Context(), authorID)
		chirpArray := make([]Chirp, 0, len(usersChirps))

		for i := range usersChirps {
			chirpGotten := Chirp{
				ID:        usersChirps[i].ID,
				CreatedAt: usersChirps[i].CreatedAt,
				UpdatedAt: usersChirps[i].UpdatedAt,
				Body:      usersChirps[i].Body,
				UserID:    usersChirps[i].AuthorID,
			}
			chirpArray = append(chirpArray, chirpGotten)
		}

		switch sortParam {
		case "asc":
			respondWithJSON(w, http.StatusOK, chirpArray)

		case "desc":
			sort.Slice(chirpArray, func(i, j int) bool { return chirpArray[i].CreatedAt.After(chirpArray[j].CreatedAt) })
			respondWithJSON(w, http.StatusOK, chirpArray)
		}

	} else {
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

		switch sortParam {
		case "asc":
			respondWithJSON(w, http.StatusOK, chirpArray)

		case "desc":
			sort.Slice(chirpArray, func(i, j int) bool { return chirpArray[i].CreatedAt.After(chirpArray[j].CreatedAt) })
			respondWithJSON(w, http.StatusOK, chirpArray)
		}
	}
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
		ID:          userData.ID,
		CreatedAt:   userData.CreatedAt,
		UpdatedAt:   userData.UpdatedAt,
		Email:       userData.Email,
		IsChirpyRed: userData.IsChirpyRed,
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
	if !isValid || err != nil {
		respondWithError(w, http.StatusUnauthorized, "Incorrect email or password")
		return
	}

	JWTtoken, err := auth.MakeJWT(userData.ID, cfg.scrt, time.Hour)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Something went wrong")
		return
	}

	refreshString := auth.MakeRefreshToken()
	reParams := database.MakeRefreshTokenParams{
		Token:  refreshString,
		UserID: userData.ID,
	}

	refreshToken, err := cfg.db.MakeRefreshToken(req.Context(), reParams)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Something went wrong")
		return
	}

	payload := user{
		ID:            userData.ID,
		CreatedAt:     userData.CreatedAt,
		UpdatedAt:     userData.UpdatedAt,
		Email:         userData.Email,
		Token:         JWTtoken,
		Refresh_Token: refreshToken.Token,
		IsChirpyRed:   userData.IsChirpyRed,
	}

	respondWithJSON(w, http.StatusOK, payload)
}

func (cfg *apiConfig) handlerRefresh(w http.ResponseWriter, req *http.Request) {
	token, err := auth.GetBearerToken(req.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "you are not authorized")
		return
	}

	userStuff, err := cfg.db.GetUserWithToken(req.Context(), token)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "token doesn't exist or is expired")
		return
	}

	newToken, err := auth.MakeJWT(userStuff.UsersID, cfg.scrt, time.Hour)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Something went wrong")
		return
	}

	payload := struct {
		Token       string `json:"token"`
		IsChirpyRed bool   `json:"is_chirpy_red"`
	}{
		Token:       newToken,
		IsChirpyRed: userStuff.IsChirpyRed,
	}
	respondWithJSON(w, http.StatusOK, payload)
}

func (cfg *apiConfig) handlerRevoke(w http.ResponseWriter, req *http.Request) {
	token, err := auth.GetBearerToken(req.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Not authorized")
		return
	}

	exists, err := cfg.db.DoesTokenExist(req.Context(), token)
	if !exists || err != nil {
		respondWithError(w, http.StatusUnauthorized, "No valid token")
		return
	}

	if err = cfg.db.UpdateToken(req.Context(), token); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Something went wrong")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (cfg *apiConfig) handlerUpdateUser(w http.ResponseWriter, req *http.Request) {
	token, err := auth.GetBearerToken(req.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Unable to update stuff")
		return
	}

	userID, err := auth.ValidateJWT(token, cfg.scrt)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "No touchy!")
		return
	}

	dec := json.NewDecoder(req.Body)
	var params struct {
		Password string `json:"password"`
		Email    string `json:"email"`
	}
	if err := dec.Decode(&params); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Something went wrong")
		return
	}

	hashedPassword, err := auth.HashPassword(params.Password)
	if err != nil {
		respondWithError(w, http.StatusExpectationFailed, "Unable to complete process")
		return
	}
	updateParams := database.UpdateUserParams{
		Email:          params.Email,
		HashedPassword: hashedPassword,
		ID:             userID,
	}
	if err := cfg.db.UpdateUser(req.Context(), updateParams); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Something went wrong")
		return
	}

	userStuff, err := cfg.db.GetUser(req.Context(), updateParams.Email)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Something went wrong while updating")
		return
	}
	updateResponse := struct {
		Email       string `json:"email"`
		IsChirpyRed bool   `json:"is_chirpy_red"`
	}{Email: params.Email, IsChirpyRed: userStuff.IsChirpyRed}

	respondWithJSON(w, http.StatusOK, updateResponse)
}

func (cfg *apiConfig) handlerDeleteChirp(w http.ResponseWriter, req *http.Request) {
	token, err := auth.GetBearerToken(req.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "not authorized to do this")
		return
	}

	userID, err := auth.ValidateJWT(token, cfg.scrt)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "not authorized to do this")
		return
	}

	maybeID := req.PathValue("chirpID")
	chirpID, err := uuid.Parse(maybeID)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Couldn't locate chirp")
		return
	}

	chirp, err := cfg.db.GetChirp(req.Context(), chirpID)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Deletion cannot be performed")
		return
	}

	if userID != chirp.UserID {
		respondWithError(w, http.StatusForbidden, "Deletion cannot be performed")
		return
	}
	params := database.DeleteChirpParams{
		ID:     chirpID,
		UserID: userID,
	}

	if err := cfg.db.DeleteChirp(req.Context(), params); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Something went wrong")
		return
	}

	w.WriteHeader(http.StatusNoContent)

}

func (cfg *apiConfig) handlerUpgradeUser(w http.ResponseWriter, req *http.Request) {
	apiKey, err := auth.GetAPIKey(req.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Not authorized without apiKey")
		return
	}

	if apiKey != cfg.pKey {
		respondWithError(w, http.StatusUnauthorized, "invalid key")
		return
	}

	dec := json.NewDecoder(req.Body)

	maybeUpgrade := webHook{}

	if err := dec.Decode(&maybeUpgrade); err != nil {
		respondWithError(w, http.StatusBadRequest, "Unable to upgrade")
		return
	}

	if maybeUpgrade.Event != "user.upgraded" {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	numRow, err := cfg.db.UpgradeUser(req.Context(), maybeUpgrade.Data.UserID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Something went wrong")
		return
	}

	if numRow == 0 {
		respondWithError(w, http.StatusNotFound, "Can't upgrade an account that doesn't exist")
		return
	}
	w.WriteHeader(http.StatusNoContent)

}
