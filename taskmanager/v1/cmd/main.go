package main

import (
	"bufio"
	"fmt"
	taskmanagerv1 "learnv2/taskmanager/v1"

	"os"
	"strings"

	"github.com/google/uuid"
)

func main() {

	// 1 task one --> random number guessing with hints
	// randomNumber := rand.IntN(100)
	// maxAttempts := 3

	// for i := maxAttempts; i > 0; i-- {
	// 	var input int
	// 	fmt.Println("Type number please: ")
	// 	fmt.Scan(&input)
	// 	if input == randomNumber {
	// 		fmt.Println("You got right")
	// 		break
	// 	} else {
	// 		Remaining := i - 1
	// 		fmt.Println("Wrong attempt you still have: ", Remaining)
	// 		hintNumber := getHint(randomNumber)
	// 		fmt.Println("Hint Number is: ", hintNumber)
	// 	}
	// }
	// fmt.Println("Better luck next time the number is ", randomNumber)
	fmt.Println("Welcome to task manager")

	scanner := bufio.NewScanner(os.Stdin)

OuterLoop:
	for true {
		fmt.Println("\nEnter number to choose a process:")
		fmt.Println("0: Get All Tasks\n1: Add Task\n2: Complete Task\n3: Exit")

		// Read the menu choice
		if !scanner.Scan() {
			break
		}
		inputType := strings.TrimSpace(scanner.Text())

		switch inputType {
		case "0":
			taskmanagerv1.GetAllTasks()

		case "1":
			fmt.Println("Enter task title:")
			if scanner.Scan() {
				inputString := scanner.Text() // Grabs the whole line, spaces allowed!
				taskmanagerv1.AddTask(inputString)
			}

		case "2":
			fmt.Println("Enter your id:")
			if scanner.Scan() {
				idStr := strings.TrimSpace(scanner.Text())

				// Safely parse the string into a UUID type
				taskId, err := uuid.Parse(idStr)
				if err != nil {
					fmt.Println("Invalid UUID format. Please try again.")
					continue
				}
				taskmanagerv1.CompleteTask(taskId)
			}

		case "3":
			fmt.Println("Good Luck")
			break OuterLoop

		default:
			fmt.Println("Invalid option, please try again.")
		}
	}

}
