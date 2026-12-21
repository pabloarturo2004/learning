package main

import "fmt"

type Vertex struct {
	Lat, Long float64
}

// A map associates keys with values.
// Its zero value is nil, and nil maps cannot store entries.
var m map[string]Vertex

// Map literals are similar to struct literals, but require keys.
// If the element type is already defined, it can be omitted.
var locations = map[string]Vertex{
	"Bell Labs": {40.68433, -74.39967},
	"Google":    {37.42202, -122.08408},
}

func main() {
	// make initializes a map and makes it ready for use.
	m = make(map[string]Vertex)

	m["Bell Labs"] = Vertex{40.68433, -74.39967}
	fmt.Println(m["Bell Labs"])
	fmt.Println(locations)

	scores := make(map[string]int)

	// Insert or update an element using m[key] = value.
	// Retrieve an element using m[key].
	scores["Answer"] = 42
	fmt.Println("The value:", scores["Answer"])

	scores["Answer"] = 48
	fmt.Println("The value:", scores["Answer"])

	// Delete an element using delete(m, key).
	delete(scores, "Answer")
	fmt.Println("The value:", scores["Answer"])

	// The two-value assignment checks whether a key exists.
	// A missing key returns the element type's zero value.
	v, ok := scores["Answer"]
	fmt.Println("The value:", v, "Present?", ok)
}
