package main

import (
	"log"
	"net/http"

	"postgres-crud/api/handler"
	"postgres-crud/internal/config"
	"postgres-crud/internal/database/postgres"
)

func main() {
	cfg := config.MustLoad()
	storage, err := postgres.New(cfg.Postgres)
	if err != nil {
		log.Fatalln("failed to create storage:", err)
	}
	defer storage.Close()

	mux := http.NewServeMux()

	mux.HandleFunc("/v1/count", handler.Count(storage))
	mux.HandleFunc("/v1/random", handler.GetRandomPhoto(storage))
	mux.HandleFunc("/v1/rating", handler.GetRatingByPhoto(storage))
	mux.HandleFunc("/v1/add-photo", handler.AddPhoto(storage))
	mux.HandleFunc("/v1/update-ratings", handler.UpdateRatings(storage))

	corsHandler := corsMiddleware(mux)

	log.Println("starting server at", cfg.HTTPServer.Address)
	server := &http.Server{
		Addr:         cfg.HTTPServer.Address,
		Handler:      corsHandler,
		ReadTimeout:  cfg.HTTPServer.Timeout,
		WriteTimeout: cfg.HTTPServer.Timeout,
		IdleTimeout:  cfg.HTTPServer.IdleTimeout,
	}
	server.ListenAndServe()
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}
