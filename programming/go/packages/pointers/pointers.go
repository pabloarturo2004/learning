package main

import "fmt"

func main() {
	i, j := 42, 2701

	// A pointer stores the memory address of a value.
	// *T represents a pointer to a value of type T; its zero value is nil.
	p := &i // & gets the memory address of i.

	// * dereferences a pointer to read or modify its value.
	fmt.Println(*p) // Read i through the pointer.
	*p = 21         // Modify i through the pointer.
	fmt.Println(i)

	p = &j       // Point to j.
	*p = *p / 37 // Modify j through the pointer.
	fmt.Println(j)

	// Go does not support pointer arithmetic.
}
