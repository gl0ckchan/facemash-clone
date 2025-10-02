package main 

import (
	"log"
	"net/http"

	"facemash/internal/config"
	"facemash/internal/crud"
	"facemash/api/handler"
)

func main() {
	cfg := config.MustLoad()
	crudClient := crud.NewClient(cfg.PostgresCrud.Address)

	mux := http.NewServeMux()

	mux.HandleFunc("/v1/count", handler.Count(crudClient))
	mux.HandleFunc("/v1/photo", handler.GetImageFromStorage(crudClient, &cfg.PicturesServer))
	mux.HandleFunc("/v1/vote", handler.Vote(crudClient))

	corsHandler := corsMiddleware(mux)

	log.Println("starting server at", cfg.HTTPServer.Address)
	server := &http.Server {
		Addr:    	  cfg.HTTPServer.Address,
		Handler: 	  corsHandler,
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