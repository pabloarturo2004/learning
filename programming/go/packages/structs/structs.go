package main

import "fmt"

// A struct groups multiple fields into a single type.
type Vertex struct {
	X, Y int
}

var (
	// Struct literals create new struct values.
	v1 = Vertex{1, 2}  // Values follow field order.
	v2 = Vertex{X: 1}  // Unspecified fields get zero values.
	v3 = Vertex{}      // All fields get zero values.
	p  = &Vertex{1, 2} // & returns a pointer to the struct.
)

func main() {
	v := Vertex{1, 2}

	// Access and modify fields using a dot.
	v.X = 4
	fmt.Println(v.X)

	// Struct pointers allow direct field access.
	// p.X is equivalent to (*p).X.
	p = &v
	p.X = 1e9

	fmt.Println(v)

	fmt.Println(v1, p, v2, v3)
}
