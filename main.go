package main

import (
	"io"
	"log"
	"net/http"
	"strings"
	"sync/atomic"
	"time"
)

type apiConfig struct {
	fileserverHits atomic.Int32
}

func main() {
	ServeMux := http.NewServeMux()
	apiCfg := apiConfig{}

	ServeMux.HandleFunc("GET /api/healthz", func(w http.ResponseWriter, req *http.Request) {

		/*bodyBytes, err := io.ReadAll(req.Body)
		if err != nil {
			http.Error(w, "Where anything?", http.StatusInternalServerError)
		}*/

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
	ServeMux.HandleFunc("POST /api/validate_chirp", apiCfg.handlerValidate)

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
