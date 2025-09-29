package main

import (
	"fmt"
	"math/rand"
)

func main() {
	// val := rand.New(rand.NewSource(42))
	// val1:= rand.New(rand.NewSource(time.Now().Unix()))
	// //from 0 to 100
	// fmt.Println(val.Intn(101))
	// fmt.Println(val1.Intn(6) + 5) // if we want to get a number from 5 to 10

	// // random float
	// fmt.Println(rand.Float64()) // from 0.0 to 1.0 by default

	for {
		fmt.Println("Welcome to the Dice Game")
		fmt.Println("1. Roll the dice")
		fmt.Println("2. Exit")
		fmt.Println("Enter your choice:")
		fmt.Println("--------------------------------")
		var choice int
		_, err := fmt.Scanln(&choice)
		if err != nil || choice != 1 && choice != 2 {
			fmt.Println("Invalid choice")
			continue
		}
		if choice == 2 {
			fmt.Println("Exiting the game")
			break
		}

		die1 := rand.Intn(6) + 1
		die2 := rand.Intn(6) + 1

		//show the results
		fmt.Println("You rolled:", die1, "and", die2)
		fmt.Println("Total:", die1 + die2)

		// Ask if the user wants to roll again
		fmt.Print("Do you want to roll again? (y/n): ")
		var rollAgain string
		_, err = fmt.Scanln(&rollAgain)
		if err != nil || rollAgain != "y" && rollAgain != "n" {
			fmt.Println("Invalid choice")
			break
		}
		if rollAgain == "n" {
			break
		}

	}

}