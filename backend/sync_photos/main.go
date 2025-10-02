package main

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"sync"
	"log"
	"net/http"
	"path/filepath"
	"time"
)

type PhotoResult struct {
	Filename string
	Success  bool
	Error    string
}

type AddPhotoRequest struct {
	Photo string `json:"photo"`
}

const DBAddress string = "http://127.0.0.1:3534"

func main() {
	files, err := os.ReadDir("/var/www/images")
	if err != nil {
		log.Fatal(err)
	}

	var filenames []string
	for _, file := range files {
		if isImageFile(file.Name()) {
			filenames = append(filenames, file.Name())
		}
	}

	log.Printf("Found %d images to process\n", len(filenames))
	addPhotosToDB(filenames)
}

func addPhotosToDB(filenames []string) {
	var wg sync.WaitGroup
	semaphore := make(chan struct{}, 10) 
	results := make(chan PhotoResult, len(filenames))

	start := time.Now()
	processed := 0

	go func() {
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()

		for range ticker.C {
			log.Printf("Progress: %d/%d photos processed", processed, len(filenames))
		}
	}()

	for _, filename := range filenames {
		wg.Add(1)
		semaphore <- struct{}{}

		go func(fname string) {
			defer wg.Done()
			defer func() { <-semaphore }()

			result := PhotoResult{Filename: fname}

			if !isPhotoInDB(fname) {
				if addPhoto(fname) {
					result.Success = true
				} else {
					result.Error = "failed to add photo"
				}
			} else {
				result.Success = true 
			}

			results <- result
			processed++
		}(filename)
	}

	wg.Wait()
	close(results)
	close(semaphore)

	successCount := 0
	for result := range results {
		if result.Success {
			successCount++
		} else {
			log.Printf("Failed: %s - %s", result.Filename, result.Error)
		}
	}

	duration := time.Since(start)
	log.Printf("✅ Completed: %d/%d photos processed in %v", successCount, len(filenames), duration)
}

func addPhoto(filename string) bool {
	request := AddPhotoRequest{
		Photo: filename,
	}

	jsonData, _ := json.Marshal(request)
	resp, err := http.Post(DBAddress+"/v1/add-photo", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return false
	}
	defer resp.Body.Close()

	return true
}

func isPhotoInDB(filename string) bool {
	request := AddPhotoRequest{
		Photo: filename,
	}

	jsonData, _ := json.Marshal(request)
	resp, err := http.Post(DBAddress+"/v1/rating", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		log.Println("error: ", err)
		return false
	}

	defer resp.Body.Close()

	log.Println("status: ", resp.StatusCode)

	body, _ := io.ReadAll(resp.Body)
	log.Printf("%s\n", string(body))

	return resp.StatusCode == 200
}

func isImageFile(filename string) bool {
	ext := filepath.Ext(filename)
	return ext == ".jpg" || ext == ".jpeg" || ext == ".png" || ext == ".webp"
}
