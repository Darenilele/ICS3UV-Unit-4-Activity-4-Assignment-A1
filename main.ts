/**
 * @author Daren Ileleji
 * @version 1.0.0
 * @date 2025-12-10
 * @fileoverview This program will ask the user for a number and see if it matches with the program's
 */

// Variables 
let userGuessNum: number = 0;
let userGuessString: string = "";

const MIN = 1;
const MAX = 10;

const PROGRAM_NUM: number = Math.floor(Math.random() * (MAX - MIN + 1)) + MIN;

// Input
userGuessString = prompt("Hello! Welcome to the guessing game, please enter a number between 1-10, or press 0 to quit") || "Invalid Response"
userGuessNum = parseInt(userGuessString)

// Processing
while (userGuessNum !== PROGRAM_NUM && userGuessNum !== 0) {
  userGuessString = prompt("Nope wrong answer! Guess again or press 0 to quit") || "Invalid Response"
  userGuessNum = parseInt(userGuessString)
}

// Output
if (userGuessNum == 0) {
  console.log("Oh well, goodbye!")
} else {
  console.log(`Congrats! You have found the right number: ${PROGRAM_NUM} !`)
}

console.log("\nDone.")

