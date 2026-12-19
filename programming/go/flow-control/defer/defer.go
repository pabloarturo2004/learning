package main

import "fmt"

func main() {
	// Defer delays execution until the surrounding function returns.
	// Arguments are evaluated immediately, but the call executes later.
	defer fmt.Println("world")

	fmt.Println("hello")

	fmt.Println("counting")

	// Deferred calls are stacked and executed in LIFO order.
	// The last deferred call runs first (reverse order).
	for i := 0; i < 10; i++ {
		defer fmt.Println(i)
	}

	fmt.Println("done")
}
