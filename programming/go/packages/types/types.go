package main

import (
	"fmt"
	"math"
	"math/cmplx"
)

// Go's basic types include:
// bool, string, integers, unsigned integers, floating-point numbers,
// and complex numbers.
//
// byte is an alias for uint8.
// rune is an alias for int32 and represents a Unicode code point.
//
// int, uint, and uintptr are usually 32 or 64 bits,
// depending on the system architecture.
// Use int unless a specific integer size or unsigned type is required.

var (
	ToBe   bool       = false
	MaxInt uint64     = 1<<64 - 1
	z      complex128 = cmplx.Sqrt(-5 + 12i)
)

func main() {
	// %T prints the variable's type, while %v prints its value.
	fmt.Printf("Type: %T Value: %v\n", ToBe, ToBe)
	fmt.Printf("Type: %T Value: %v\n", MaxInt, MaxInt)
	fmt.Printf("Type: %T Value: %v\n", z, z)

	// Type conversions use T(v) to convert a value to type T.
	// Go requires explicit conversions when assigning values of different types.
	var x, y int = 3, 4
	var f float64 = math.Sqrt(float64(x*x + y*y))
	var result uint = uint(f)

	fmt.Println(x, y, result)

	// Go infers a variable's type from its initial value when no type is specified.
	// Typed values preserve their type, while untyped numeric constants
	// default to int, float64, or complex128 depending on their form.
	v := 42
	fmt.Printf("v is of type %T\n", v)
}
