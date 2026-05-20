package main

import (
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
)

func check(e error) {
	if e != nil {
		panic(e)
	}
}

func parseConfig(name string) error {
	path, err := os.Getwd()
	check(err)
	actualPath := filepath.Join(path, name)

	fmt.Printf("actual path of dir is: %s\n", actualPath)

	data, err := os.ReadFile(actualPath)

	check(err)

	fmt.Println(string(data))

	return err
}

func getHint(randomNumber int) int {
	rang := rand.IntN(5)

	if rand.IntN(2) == 0 {
		return randomNumber + rang
	}

	return randomNumber - rang
}

func main() {

	randomNumber := rand.IntN(100)
	maxAttempts := 3

	for i := maxAttempts; i > 0; i-- {
		var input int
		fmt.Println("Type number please: ")
		fmt.Scan(&input)
		if input == randomNumber {
			fmt.Println("You got right")
			break
		} else {
			Remaining := i - 1
			fmt.Println("Wrong attempt you still have: ", Remaining)
			hintNumber := getHint(randomNumber)
			fmt.Println("Hint Number is: ", hintNumber)
		}
	}
	fmt.Println("Better luck next time the number is ", randomNumber)

}
