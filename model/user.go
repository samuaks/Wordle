package model

import (
	"fmt"
)

type User struct {
	Username        string
	GamesPlayed     int
	GamesWon        int
	GamesLost       int
	AverageAttempts float64
}

func NewUser(username string) *User {
	return &User{Username: username}
}

func (u *User) AddGame(won bool, attempts int) {
	u.GamesPlayed++
	if won {
		u.GamesWon++
	}
	u.AverageAttempts = float64(attempts) / float64(u.GamesPlayed)
}

func (u *User) GetStats() string {
	return fmt.Sprintf("Stats for %s:\nGames played: %d\nGames won: %d\nAverage attempts per game: %.2f\n", u.Username, u.GamesPlayed, u.GamesWon, u.AverageAttempts)
}
