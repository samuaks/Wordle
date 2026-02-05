package io

import (
	f"fmt"
	"bufio"
	"os"
	c"koodWordle/constants"
	"strings"
	"fmt"
)


func CreateUser() (string, bool) {
	f.Print(c.ENTER_NAME)
	// f.Scan(&input)
	scanner := bufio.NewScanner(os.Stdin)
	if !scanner.Scan() {
		return "", true
	}
	text := scanner.Text()
	trimmed := strings.TrimSpace(text)
	return trimmed, false
}

// func GetWord() (string, bool) {
// 	args, reject := validateArgs()
// 	if reject {
// 		return "", true
// 	}
// 	i, err := s.ParseInt(args[0], 10, 32)
// 	if err != nil {
// 		f.Println("Invalid command-line argument. Please launch with a valid number.")
// 		return "", true


// 	}
// 	word, rej := getWordFromFile(int(i))
// 	if rej {
// 		f.Println("Enter your username: Invalid word number.")
// 		f.Println("Press Enter to exit...")
// 		bufio.NewReader(os.Stdin).ReadByte()
// 		return "", true
// 	}
// 	return word, false
// }


func validateArgs() (args []string, reject bool) {
	args = os.Args
	if len(args) > 1 {
		return []string{args[1]}, false
	} else {
		f.Println("Please provide a number as command line argument")
		return nil, true
	}
	return nil, true
}


func GetWordFromFile() ([]string, error) {
	file, err := os.Open("wordle-words.txt")
	if err != nil {
		f.Println("Error with :", err)
		return nil, err
	}
		defer file.Close()
		scanner := bufio.NewScanner(file)
		var wordList []string
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line != "" {
				wordList = append(wordList, strings.ToLower(line))
			}
		}
		if err := scanner.Err(); err != nil {
			return nil, err
		}
		return wordList, nil

}


func checkWordInWords(guess string) bool {
	file, err := os.Open("wordle-words.txt")
	if err != nil {
		f.Println("Error with :", err)
		return false
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		if scanner.Text() == guess {
			return true
		}
	}
	return false
}

func ValidateGuess(guess string, words []string) bool {
	for _,r:= range guess {
		if !(r >= 'a' && r <= 'z') {
			f.Println(c.WRONG_GUESS_TYPE)
			return false
		}
	}
	if len(guess) != 5 {
		f.Println(c.WRONG_GUESS_LENGTH)
		return false
	}
	for _,s := range words {
		if guess == s {
			return true
		}
	}
	fmt.Println(c.WRONG_GUESS_NOT_FOUND)
	return false

	// found := checkWordInWords(guess)
	// if !found {
	// 	f.Println(c.WRONG_GUESS_NOT_FOUND)
	// 	return false
	// }
	// return true

}
