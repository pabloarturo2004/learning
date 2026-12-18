package main

import "fmt"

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

func main() {
	fmt.Println(add(42, 13))
	fmt.Println(sum(42, 13))
	fmt.Println(swap("hello", "world"))
	fmt.Println(split(17))
}
