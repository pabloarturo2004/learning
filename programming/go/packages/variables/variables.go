package main

import "fmt"

// The var statement declares variables.
// The type is written after the variable names.
// Variables can be declared at package or function level.
var c, python, java bool

// Variables can be initialized when declared.
// If an initializer is present, the type can be omitted.
// The variable takes the type of its initializer.
var i, j int = 1, 2

func main() {
	// Function-level variable declaration.
	var x int

	// Variables declared without an initial value receive their zero value.
	// Numeric types: 0, boolean: false, string: "".
	fmt.Println(x, c, python, java)

	// Multiple variables can be initialized with different types.
	var c, python, java = true, false, "no!"
	fmt.Println(x, c, python, java)

	// The := short declaration can replace var when the type is omitted.
	// It is only available inside functions.
	k := 3
	a, b, language := true, false, "no!"

	fmt.Println(i, j, k, a, b, language)
}
