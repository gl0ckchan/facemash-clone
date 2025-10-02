package handler

import (
	"encoding/json"
	"log"
	"net/http"

	"postgres-crud/internal/database/postgres"
)

type GetRatingRequest struct {
	Photo string `json:"photo"`
}

type AddPhotoRequest struct {
	Photo string `json:"photo"`
}

type UpdateRatingsRequest struct {
	Winner       string  `json:"winner"`
	WinnerRating float64 `json:"winnerRating"`
	Loser        string  `json:"loser"`
	LoserRating  float64 `json:"loserRating"`
}

func Count(db *postgres.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const op = "api.handler.Count"
		w.Header().Set("Content-Type", "application/json")

		count, err := db.Count()
		if err != nil {
			log.Println(op, "error counting from db:", err)
			http.Error(w, "Error counting", http.StatusInternalServerError)
			return
		}

		response := struct {
			Count int `json:"count"`
		}{
			Count: count,
		}

		err = json.NewEncoder(w).Encode(response)
		if err != nil {
			log.Println(op, "error encoding JSON response:", err)
			http.Error(w, "Error encoding JSON", http.StatusInternalServerError)
			return
		}
	}
}

func GetRandomPhoto(db *postgres.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const op = "api.handler.GetRandomPhoto"
		w.Header().Set("Content-Type", "application/json")

		photo, err := db.GetRandomPhoto()
		if err != nil {
			log.Println(op, "error getting photo from db:", err)
			http.Error(w, "Error getting photo", http.StatusInternalServerError)
			return
		}

		response := struct {
			Photo string `json:"photo"`
		}{
			Photo: photo,
		}

		err = json.NewEncoder(w).Encode(response)
		if err != nil {
			log.Println(op, "error encoding JSON response:", err)
			http.Error(w, "Error encoding JSON", http.StatusInternalServerError)
			return
		}
	}
}

func GetRatingByPhoto(db *postgres.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const op = "api.handler.UpdateRatings"
		w.Header().Set("Content-Type", "application/json")

		var req GetRatingRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			log.Println(op, "error decoding JSON request:", err)
			http.Error(w, "Invalid request", http.StatusBadRequest)
			return
		}

		rating, err := db.GetRatingByPhoto(req.Photo)
		if err != nil {
			log.Println(op, "error updating ratings:", err)
			http.Error(w, "Error updating ratings", http.StatusInternalServerError)
			return
		}

		response := struct {
			Rating float64 `json:"rating"`
		}{
			Rating: rating,
		}

		err = json.NewEncoder(w).Encode(response)
		if err != nil {
			log.Println(op, "error encoding JSON response:", err)
			http.Error(w, "Error encoding JSON", http.StatusInternalServerError)
			return
		}
	}
}

func UpdateRatings(db *postgres.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const op = "api.handler.UpdateRatings"
		w.Header().Set("Content-Type", "application/json")

		var req UpdateRatingsRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			log.Println(op, "error decoding JSON request:", err)
			http.Error(w, "Invalid request", http.StatusBadRequest)
			return
		}

		err := db.UpdateRatings(req.Winner, req.WinnerRating, req.Loser, req.LoserRating)
		if err != nil {
			log.Println(op, "error updating ratings:", err)
			http.Error(w, "Error updating ratings", http.StatusInternalServerError)
			return
		}

		err = json.NewEncoder(w).Encode(map[string]string{"result": "success"})
		if err != nil {
			log.Println(op, "error encoding JSON response:", err)
			http.Error(w, "Error encoding JSON", http.StatusInternalServerError)
			return
		}
	}
}

func AddPhoto(db *postgres.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const op = "api.handler.AddPhoto"
		w.Header().Set("Content-Type", "application/json")

		var req AddPhotoRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			log.Println(op, "error decoding JSON request:", err)
			http.Error(w, "Invalid request", http.StatusBadRequest)
			return
		}

		id, err := db.AddPhoto(req.Photo)
		if err != nil {
			log.Println(op, "error adding photo:", err)
			http.Error(w, "Error adding photo", http.StatusInternalServerError)
			return
		}

		err = json.NewEncoder(w).Encode(map[string]int{"id": id})
		if err != nil {
			log.Println(op, "error encoding JSON response:", err)
			http.Error(w, "Error encoding JSON", http.StatusInternalServerError)
			return
		}
	}
}
