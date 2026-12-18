package main

import "fmt"

// Constants are declared using the const keyword.
// They can be character, string, boolean, or numeric values.
// Constants cannot be declared using the := syntax.
const Pi = 3.14

// Numeric constants are high-precision values.
// Untyped constants take the type required by their context.
// Their values must fit within the limits of the target type.
const (
	// Create a huge number by shifting 1 bit left 100 places.
	Big = 1 << 100

	// Shift it right 99 places, resulting in 2.
	Small = Big >> 99
)

func needInt(x int) int { return x*10 + 1 }

func needFloat(x float64) float64 {
	return x * 0.1
}

func main() {
	// Constants can also be declared inside functions.
	const World = "世界"
	fmt.Println("Hello", World)
	fmt.Println("Happy", Pi, "Day")

	const Truth = true
	fmt.Println("Go rules?", Truth)

	// Untyped numeric constants adapt to the type required by the context.
	fmt.Println(needInt(Small))
	fmt.Println(needFloat(Small))
	fmt.Println(needFloat(Big))

	// Big cannot be converted to int because it exceeds the integer limit.
	// fmt.Println(needInt(Big)) // Compile-time error.
}
