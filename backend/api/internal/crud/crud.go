package crud 

import (
    "encoding/json"
    "net/http"
    "bytes"
)

type UpdateRatingsRequest struct {
	Winner       string  `json:"winner"`
	WinnerRating float64 `json:"winnerRating"`
	Loser        string  `json:"loser"`
	LoserRating  float64 `json:"loserRating"`
}

type Client struct {
    baseURL string
    client  *http.Client
}

func NewClient(baseURL string) *Client {
    return &Client{
        baseURL: baseURL,
        client:  &http.Client{},
    }
}

func (c *Client) Count() (int, error) {
    resp, err := c.client.Get(c.baseURL + "/v1/count")
    if err != nil {
        return 0, err
    }
    defer resp.Body.Close()

    var result struct {
        Count int `json:"count"`
    }
    if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
        return 0, err
    }

    return result.Count, nil
}

func (c *Client) GetRandomPhoto() (string, error) {
	resp, err := c.client.Get(c.baseURL + "/v1/random")
    if err != nil {
        return "", err
    }
    defer resp.Body.Close()

    var result struct {
		Photo string `json:"photo"`
    }
    if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
        return "", err
    }

    return result.Photo, nil
}

func (c *Client) GetRatingByPhoto(photo string) (float64, error) {
	ratingRequest := struct {
		Photo string `json:"photo"`
	}{
		Photo: photo,
	}

	jsonData, _ := json.Marshal(ratingRequest)

	resp, err := c.client.Post(c.baseURL + "/v1/rating", "application/json", bytes.NewBuffer(jsonData))
    if err != nil {
        return 0, err
    }
    defer resp.Body.Close()

    var result struct {
		Rating float64 `json:"rating"`
    }
    if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
        return 0, err
    }

    return result.Rating, nil
}

func (c *Client) UpdateRatings(winner string, winnerRating float64, loser string, loserRating float64) error {
	request := UpdateRatingsRequest {
		Winner: winner,
		WinnerRating: winnerRating,
		Loser: loser,
		LoserRating: loserRating,
	}

	jsonData, _ := json.Marshal(request)

	resp, err := c.client.Post(c.baseURL + "/v1/update-ratings", "application/json", bytes.NewBuffer(jsonData))
    if err != nil {
        return err
    }
    defer resp.Body.Close()

    var result struct {
		Result string `json:"result"`
    }
    if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
        return err
    }

    return nil
}
