package main

import (
	"fmt"
	"time"
)

func main() {

	channel := make(chan string)

	go boring("boring!", channel)

	for i := 0; i < 50; i++ {
		fmt.Printf("you say: %q\n", <-channel)
	}

	fmt.Println("You're boring; I'm leaving.")
}

func boring(msg string, c chan string) {
	for i := 0; ; i++ {
		c <- fmt.Sprintf("%s %d", msg, i)
		time.Sleep(time.Second / 60)
	}
}
