package game

import (
	f "fmt"
	c "koodWordle/constants"
	"os"
	"strings"
	"strconv"
)

type Feedback struct {
	index       int
	char        rune
	right_place bool
}



func UploadStats(userName, word string, attempts int, won bool) {
	result := "loss"
	if won {
		result = "win"
	}


	file, err := os.OpenFile("stats.csv", os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0600)
	if err != nil {
		return
	}
	defer file.Close()

	str := userName + ","+word+"," + strconv.Itoa(attempts) + "," + result + "\n"
	file.WriteString(str)

}

func gameLost(attempts int, word string) (isGameLost bool) {
	if attempts <= 0 {
		f.Printf(c.GAME_OVER_LOST+"\n", word)
		return true
	}
	return false
}

func gameWon(text, word string) (isGameOver bool) {
	isGameOver = (text == word)
	if isGameOver {
		f.Println(c.GAME_OVER_WON)
	}
	return
}

func getRemaining(alphabet string, attempts_counter int) {
	formatted := ""
	for _, ch := range alphabet {
		formatted += string(ch) + " "
	}
	formatted = strings.ToUpper(formatted)
	f.Printf(c.REMAINING+"\n", formatted)
	f.Printf(c.ATTEMTPS+"\n", attempts_counter)
}


func GetFeedback(guess, word string) string {
	guess = strings.ToUpper(guess)
	word = strings.ToUpper(word)
	gBytes := []byte(guess)
	wBytes := []byte(word)
	var yellow []byte

	feedbackSlice := make([]string, len(gBytes))

	for i:=0; i<len(gBytes); i++ {
		if gBytes[i] == wBytes[i] {
			feedbackSlice[i] = c.Green + string(gBytes[i]) + c.Reset
		} else {
			yellow = append(yellow, wBytes[i])
		}
	}

	for j := range gBytes {
		if feedbackSlice[j] != "" {
			continue
		}
		ch := gBytes[j]
		index := checkForYellow(yellow, ch)
		if index >= 0 {
			feedbackSlice[j] = c.Yellow + string(ch) + c.Reset
			yellow = append(yellow[:index], yellow[index+1:]...)
		} else {
			feedbackSlice[j] = c.White + string(ch) + c.Reset
		}
	}
	return strings.Join(feedbackSlice, "")
}

func checkForYellow(yellow []byte, ch byte) int {
	for i:=range yellow {
		if yellow[i] == ch {
			return i
		}
	}
	return -1
}



func GetUsedCharacters(guess string, word string, used []byte) []byte {
	guess = strings.ToUpper(guess)
	word = strings.ToUpper(word)

	for i,r := range guess {
		b:= guess[i]
		if !strings.ContainsRune(word, r) {
			if !NotDuplicate(b, used) {
				used = append(used, b)
			}
		}
	}
	return used

}


func NotDuplicate(b byte, list []byte) bool {
	for i:=range list {
		if list[i] == b {
			return true
		}
	}
	return false
}


func BuildRemainder(used []byte) string {
	var remainder []string
	for i := 'A'; i<='Z'; i++ {
		if !NotDuplicate(byte(i), used) {
			remainder = append(remainder, string(i))
		}
	}
	return strings.Join(remainder, " ")+ " "
}
