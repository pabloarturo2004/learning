package main

import (
	"fmt"
	"math"
)

// If statements do not require parentheses, but braces are required.
func sqrt(x float64) string {
	if x < 0 {
		return sqrt(-x) + "i"
	}
	return fmt.Sprint(math.Sqrt(x))
}

// An if statement can include a short statement before the condition.
// Variables declared there are only accessible within the if-else scope.
func pow(x, n, lim float64) float64 {
	if v := math.Pow(x, n); v < lim {
		return v
	} else {
		// Variables declared in the if statement are also available in else.
		fmt.Printf("%g >= %g\n", v, lim)
	}
	// v is not accessible here.
	return lim
}

func main() {
	fmt.Println(sqrt(2), sqrt(-4))

	fmt.Println(
		pow(3, 2, 10),
		pow(3, 3, 20),
	)
}
