package main

import (
	g"koodWordle/game"
	"koodWordle/io"
	f "fmt"
	"koodWordle/model"
	"bufio"
	"os"
	"strings"
	s "strconv"
	c"koodWordle/constants"
)

func main() {
	userName := ""
	attempts := 0
	var usedCharacters []byte
	var won bool
	args := os.Args
	if len(args) < 2 {
			f.Println("Please provide a number as command line argument")
			return
	}
	wordList, err := io.GetWordFromFile()
	i, err := s.Atoi(args[1])
	if err != nil {
		f.Println("Invalid command-line argument. Please launch with a valid number.")
		return
	}
	f.Print("Enter your username: ")
	if  i < 0 || i >= len(wordList) {
		f.Println("Invalid word number.")
		f.Println("Press Enter to exit...")
		return
	}

	// if err != nil {
	// 	f.Println("Could not read word list")
	// 	return
	// }

	scanner := bufio.NewScanner(os.Stdin)
	if !scanner.Scan() {
		return
	}

	userName = strings.TrimSpace(scanner.Text())
	user := model.NewUser(userName)
	word := strings.ToLower(wordList[i])
	f.Println(c.WELCOME)
	f.Print(c.ENTER_GUESS)


	for attempts < 6 {
		if !scanner.Scan() {
			return
		}

		guess := strings.TrimSpace(strings.ToLower(scanner.Text()))
		if !io.ValidateGuess(guess, wordList) {
			f.Print(c.ENTER_GUESS)
			continue
		}
		attempts++

		if strings.ToLower(guess) == word {
			won = true
			f.Println(c.GAME_OVER_WON)
			break
		}

		usedCharacters = g.GetUsedCharacters(guess, word, usedCharacters)
		feedback := g.GetFeedback(guess, word)
		f.Println(c.FEEDBACK,feedback)
		f.Println(c.REMAINING, g.BuildRemainder(usedCharacters))
		f.Printf(c.ATTEMTPS, 6-attempts)

		if attempts < 6 {
			f.Print(c.ENTER_GUESS)
		}
	}

	if !won {
		f.Printf(c.GAME_OVER_LOST, word)
	}

	user.AddGame(won, attempts)
	g.UploadStats(userName, word, attempts, won)

	f.Print(c.STATS)


	if !scanner.Scan() {
		return
	}

	answer := strings.TrimSpace(strings.ToLower(scanner.Text()))
	if answer == "yes" {
		f.Print(user.GetStats())
		f.Println("Press Enter to exit...")
		scanner.Scan()
	} else if answer == "no" {
		f.Println("Press Enter to exit...")
		scanner.Scan()
	}
}
