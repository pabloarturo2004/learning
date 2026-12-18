package main

import (
	"fmt"
	"math"
	"math/rand"
)

func main() {
	// By convention, a package name matches the last element of its import path.
	// For example, "math/rand" uses the package name "rand".
	fmt.Println("My favorite number is", rand.Intn(10))

	// A name is exported if it starts with a capital letter.
	// Exported names are accessible from other packages.
	// Names starting with a lowercase letter are not exported.
	fmt.Println(math.Pi) // Pi is exported; pi is not.
}
