package main

import (
	"fmt"
	"math"
)

// A function can take zero or more arguments.
// Parameter types are declared after their names.
func add(x int, y int) int {
	return x + y
}

// Consecutive parameters sharing the same type can omit repeated types.
// Instead of (x int, y int), we can write (x, y int).
func sum(x, y int) int {
	return x + y
}

// A function can return any number of results.
func swap(x, y string) (string, string) {
	return y, x
}

// Go supports named return values.
// They act as variables declared at the beginning of the function.
// A bare return returns their current values.
func split(sum int) (x, y int) {
	x = sum * 4 / 9
	y = sum - x
	return
}

// Functions are values and can be passed as arguments or returned.
// The parameter fn accepts a function with two float64 arguments
// and one float64 result.
func compute(fn func(float64, float64) float64) float64 {
	return fn(3, 4)
}

// A function can return a closure that references variables outside its body.
// Each closure keeps its own copy of the referenced variables.
func adder() func(int) int {
	sum := 0

	return func(x int) int {
		sum += x
		return sum
	}
}

func main() {
	fmt.Println(add(42, 13))
	fmt.Println(sum(42, 13))
	fmt.Println(swap("hello", "world"))
	fmt.Println(split(17))

	// An anonymous function can be assigned to a variable.
	// Here, hypot calculates the hypotenuse of a right triangle.
	hypot := func(x, y float64) float64 {
		return math.Sqrt(x*x + y*y)
	}

	fmt.Println(hypot(5, 12))

	// Functions can be passed as arguments.
	fmt.Println(compute(hypot))

	// Package functions can also be passed as arguments.
	fmt.Println(compute(math.Pow))

	// Each call to adder creates a closure with its own sum variable.
	pos, neg := adder(), adder()

	fmt.Println(
		pos(1),  // 1
		pos(2),  // 3
		neg(-1), // -1
	)
}
