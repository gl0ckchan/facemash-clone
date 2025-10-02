package handler

import (
	"encoding/json"
	"log"
	"net/http"

	"facemash/internal/crud"
	"facemash/internal/config"
	"facemash/pkg/elo"
)

type CountResponse struct {
	Total int `json:"total"`
}

type VoteRequest struct {
    Winner string `json:"winner"`
    Loser  string `json:"loser"`
}

func Count(db *crud.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const op = "api.handler.Count"
		w.Header().Set("Content-Type", "application/json")

		total, err := db.Count()

		response := struct {
			Total int `json:"total"`
		}{
			Total: total,
		}

		err = json.NewEncoder(w).Encode(response)
		if err != nil {
			log.Println(op, "error encoding JSON response:", err)
			http.Error(w, "Error encoding JSON", http.StatusInternalServerError)
			return
		}
	}
}

func GetImageFromStorage(db *crud.Client, cfg *config.PicturesServer) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const op = "api.handler.GetImageFromStorage"
		w.Header().Set("Content-Type", "application/json")

		photoPath, err := db.GetRandomPhoto()
		if err != nil {
			log.Println(op, "error getting photo from db:", err)
			http.Error(w, "Error getting photo", http.StatusInternalServerError)
			return
		}

		photoURL := cfg.Address + cfg.Folder + photoPath
		photoResponse, err := http.Get(photoURL)
		if err != nil {
			log.Println(op, "error getting photo:", err)
			return
		}
		defer photoResponse.Body.Close()

		if photoResponse.StatusCode != http.StatusOK {
			log.Println(op, "received non-OK HTTP status:", photoResponse.Status)
			http.Error(w, "Error getting photo", http.StatusInternalServerError)
			return
		}

		response := struct {
			Photo string `json:"photo"`
		}{
			Photo: photoPath,
		}

		err = json.NewEncoder(w).Encode(response)
		if err != nil {
			log.Println(op, "error encoding JSON response:", err)
			http.Error(w, "Error encoding JSON", http.StatusInternalServerError)
			return
		}
	}
}

func Vote(db *crud.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const op = "api.handler.Vote"

		var req VoteRequest
        if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        	log.Println(op, "error decoding JSON request:", err)
            http.Error(w, "Invalid request", http.StatusBadRequest)
            return
        }

        oldWinnerRating, err := getRatingByPhoto(db, req.Winner)
        if err != nil {
        	log.Println(op, "error getting rating:", err)
            http.Error(w, "Error getting rating", http.StatusInternalServerError)
            return
        }

        oldLoserRating, err := getRatingByPhoto(db, req.Loser)
        if err != nil {
        	log.Println(op, "error getting rating:", err)
            http.Error(w, "Error getting rating", http.StatusInternalServerError)
            return
        }

        newWinnerRating, newLoserRating := elo.Calculate(float64(oldWinnerRating), float64(oldLoserRating))

		err = db.UpdateRatings(req.Winner, newWinnerRating, req.Loser, newLoserRating)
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

func getRatingByPhoto(db *crud.Client, photo string) (float64, error) {
	const op = "api.handler.GetRatingByPhoto"

	rating, err := db.GetRatingByPhoto(photo)
	if err != nil {
		log.Println(op, "error getting rating:", err)
		return 0, err
	}

	return rating, nil
}