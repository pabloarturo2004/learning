package main

import (
	"fmt"
	"runtime"
	"time"
)

func main() {
	// Switch executes the first matching case.
	// Cases are evaluated from top to bottom.
	// Go adds break automatically; cases don't fall through.
	// Case values don't need to be constants or integers.
	switch os := runtime.GOOS; os {
	case "darwin":
		fmt.Println("macOS.")
	case "linux":
		fmt.Println("Linux.")
	default:
		// Runs when no case matches.
		fmt.Printf("%s.\n", os)
	}

	fmt.Println("When's Saturday?")
	today := time.Now().Weekday()

	// Case expressions are evaluated only when reached.
	// Evaluation stops after the first matching case.
	switch time.Saturday {
	case today + 0:
		fmt.Println("Today.")
	case today + 1:
		fmt.Println("Tomorrow.")
	case today + 2:
		fmt.Println("In two days.")
	default:
		fmt.Println("Too far away.")
	}

	t := time.Now()

	// A switch without a condition is equivalent to switch true.
	// Useful for replacing long if-else chains.
	switch {
	case t.Hour() < 12:
		fmt.Println("Good morning!")
	case t.Hour() < 17:
		fmt.Println("Good afternoon.")
	default:
		fmt.Println("Good evening.")
	}
}
