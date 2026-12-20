package main

import "fmt"

func main() {
	// [n]T defines an array of n values of type T.
	// Array length is fixed and part of its type.
	var a [2]string

	// Access and modify elements using their index.
	a[0] = "Hello"
	a[1] = "World"

	fmt.Println(a[0], a[1])
	fmt.Println(a)

	// Initialize an array using an array literal.
	primes := [6]int{2, 3, 5, 7, 11, 13}
	fmt.Println(primes)
}
