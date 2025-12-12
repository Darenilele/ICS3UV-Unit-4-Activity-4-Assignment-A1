/**
 * @author Daren
 * @version 1.0.0
 * @date 2025-12-10
 * @fileoverview This program will ask the user for a number and see if it matches with the program's
 */

package main

import (
	"fmt"
	"math/rand/v2"
)

func main() {

	// Variables 
	var userGuessNum int

	const MIN = 1
	const MAX = 10

	// Random number using math/rand/v2
	PROGRAM_NUM := rand.IntN(MAX-MIN+1) + MIN

	// Input
	fmt.Println("Hello! Welcome to the guessing game, please enter a number between 1-10, or press 0 to quit")
	fmt.Scanln(&userGuessNum)

	// Processing
	for userGuessNum != PROGRAM_NUM && userGuessNum != 0 {
		fmt.Println("Nope wrong answer! Guess again or press 0 to quit")
		fmt.Scanln(&userGuessNum)
	}

	// Output
	if userGuessNum == 0 {
		fmt.Println("Oh well, goodbye!")
	} else {
		fmt.Printf("Congrats! You have found the right number: %d !\n", PROGRAM_NUM)
	}

	fmt.Println("\nDone.")
}
