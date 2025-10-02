package elo

import (
	"math"
)

func Calculate(winnerRating, loserRating float64) (float64, float64) {
	k := 32.0

	expectedWinnerRating := 1 / (1 + math.Pow(10, (loserRating - winnerRating) / 400.0))
	expectedLoserRating  := 1 - expectedWinnerRating

	newWinnerRating := winnerRating + k * (1 - expectedWinnerRating)
	newLoserRating  := loserRating  + k * (0 - expectedLoserRating)

	return newWinnerRating, newLoserRating
}