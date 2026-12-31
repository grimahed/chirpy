package main

import (
	"database/sql"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"sync/atomic"
	"time"

	_ "github.com/lib/pq"

	"github.com/google/uuid"
	"github.com/grimahed/chirpy/internal/database"
	"github.com/joho/godotenv"
)

type apiConfig struct {
	fileserverHits atomic.Int32
	db             *database.Queries
	pf             string
	scrt           string
	pKey           string
}

type webHook struct {
	Event string `json:"event"`
	Data  struct {
		UserID uuid.UUID `json:"user_id"`
	}
}

type user struct {
	ID            uuid.UUID `json:"id"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
	Email         string    `json:"email"`
	Token         string    `json:"token"`
	Refresh_Token string    `json:"refresh_token"`
	IsChirpyRed   bool      `json:"is_chirpy_red"`
}

func main() {
	godotenv.Load()
	dbURL := os.Getenv("DB_URL")
	platform := os.Getenv("PLATFORM")
	secret := os.Getenv("SECRET")
	polkaKey := os.Getenv("POLKA_KEY")
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatal(err)
	}
	dbQueries := database.New(db)

	apiCfg := apiConfig{
		fileserverHits: atomic.Int32{},
		db:             dbQueries,
		pf:             platform,
		scrt:           secret,
		pKey:           polkaKey,
	}

	ServeMux := http.NewServeMux()

	ServeMux.HandleFunc("GET /api/healthz", func(w http.ResponseWriter, req *http.Request) {

		readThis := strings.NewReader("OK")
		read, err := io.ReadAll(readThis)
		if err != nil {
			log.Print("This should literally be impossible")
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		w.Write(read)
	})

	ServeMux.HandleFunc("GET /admin/metrics", apiCfg.handlerMetrics)
	ServeMux.HandleFunc("POST /admin/reset", apiCfg.handlerReset)
	ServeMux.HandleFunc("POST /api/chirps", apiCfg.handlerValidateAndPost)
	ServeMux.HandleFunc("POST /api/users", apiCfg.handlerCreateUser)
	ServeMux.HandleFunc("POST /api/login", apiCfg.handlerLogin)
	ServeMux.HandleFunc("POST /api/refresh", apiCfg.handlerRefresh)
	ServeMux.HandleFunc("POST /api/revoke", apiCfg.handlerRevoke)
	ServeMux.HandleFunc("PUT /api/users", apiCfg.handlerUpdateUser)
	ServeMux.HandleFunc("POST /api/polka/webhooks", apiCfg.handlerUpgradeUser)
	ServeMux.HandleFunc("GET /api/chirps", apiCfg.handlerGetChirps)
	ServeMux.HandleFunc("GET /api/chirps/{chirpID}", apiCfg.handlerGetChirp)
	ServeMux.HandleFunc("DELETE /api/chirps/{chirpID}", apiCfg.handlerDeleteChirp)
	ServeMux.Handle("/app/", apiCfg.middlewareMetricsInc(http.StripPrefix("/app", http.FileServer(http.Dir(".")))))
	s := &http.Server{
		Addr:         ":8080",
		Handler:      ServeMux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
	}
	if err := s.ListenAndServe(); err != nil {
		log.Println(err)
	}
}
