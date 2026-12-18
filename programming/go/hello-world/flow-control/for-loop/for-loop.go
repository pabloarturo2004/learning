package main

import "fmt"

func main() {
	sum := 0

	// Go uses the for loop as its only looping construct.
	// Initialization and post statements are optional.
	// Parentheses are not required, but braces are required.
	for i := 0; i < 10; i++ {
		sum += i
	}
	fmt.Println(sum)

	// A for loop can omit initialization and post statements.
	sum = 1
	for sum < 1000 {
		sum += sum
	}
	fmt.Println(sum)

	// Omitting the condition creates an infinite loop.
	// for {
	// }
}
