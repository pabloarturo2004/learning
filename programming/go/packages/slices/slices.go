package main

import (
	"fmt"
	"strings"
)

var pow = []int{1, 2, 4, 8, 16, 32, 64, 128}

func main() {
	// A slice is a dynamically-sized view of an underlying array.
	// []T defines a slice with elements of type T.
	// [low:high] includes low and excludes high.
	primes := [6]int{2, 3, 5, 7, 11, 13}
	s := primes[1:4]
	fmt.Println(s)

	// Slices share an underlying array; modifying one affects the others.
	names := [4]string{"John", "Paul", "George", "Ringo"}
	a := names[0:2]
	b := names[1:3]
	b[0] = "XXX"
	fmt.Println(a, b)
	fmt.Println(names)

	// Slice literals create an array and a slice that references it.
	q := []int{2, 3, 5, 7, 11, 13}
	fmt.Println(q)

	r := []bool{true, false, true, true, false, true}
	fmt.Println(r)

	// Struct types can also be used as slice elements.
	s2 := []struct {
		i int
		b bool
	}{
		{2, true},
		{3, false},
		{5, true},
		{7, true},
		{11, false},
		{13, true},
	}
	fmt.Println(s2)

	// Slice bounds can be omitted: low defaults to 0,
	// and high defaults to the length of the underlying array.
	nums := []int{2, 3, 5, 7, 11, 13}
	fmt.Println(nums[1:4])
	fmt.Println(nums[:2])
	fmt.Println(nums[1:])
	fmt.Println(nums[:])

	// len() returns the number of elements.
	// cap() returns available elements from the starting index.
	values := []int{2, 3, 5, 7, 11, 13}
	printSlice(values)

	// Re-slicing changes the length within the available capacity.
	values = values[:0]
	printSlice(values)
	values = values[:4]
	printSlice(values)
	values = values[2:]
	printSlice(values)

	// The zero value of a slice is nil.
	// A nil slice has zero length and capacity, with no underlying array.
	var empty []int
	fmt.Println(empty, len(empty), cap(empty))

	if empty == nil {
		fmt.Println("nil!")
	}

	// make() creates a slice with a specified length.
	// It allocates a zeroed underlying array.
	a2 := make([]int, 5)
	printSliceNamed("a", a2)

	// The third argument specifies the capacity.
	b2 := make([]int, 0, 5)
	printSliceNamed("b", b2)

	// Slices can be extended within their capacity.
	c := b2[:2]
	printSliceNamed("c", c)
	d := c[2:5]
	printSliceNamed("d", d)

	// Slices can contain any type, including other slices.
	// This creates a two-dimensional slice.
	board := [][]string{
		{"_", "_", "_"},
		{"_", "_", "_"},
		{"_", "_", "_"},
	}

	// Access and modify elements using multiple indexes.
	board[0][0] = "X"
	board[2][2] = "O"
	board[1][2] = "X"
	board[1][0] = "O"
	board[0][2] = "X"

	// Iterate through the rows and print the board.
	for i := 0; i < len(board); i++ {
		fmt.Printf("%s\n", strings.Join(board[i], " "))
	}

	// append() adds elements to the end of a slice.
	// It also works with nil slices.
	var numbers []int
	printSlice(numbers)

	numbers = append(numbers, 0)
	printSlice(numbers)

	// The slice grows automatically when needed.
	numbers = append(numbers, 1)
	printSlice(numbers)

	// Multiple elements can be appended at once.
	numbers = append(numbers, 2, 3, 4)
	printSlice(numbers)

	// If capacity is insufficient, append allocates a new array.
	// Always use the returned slice.

	// range iterates over a slice, returning its index and element.
	// The element is a copy, so modifying it won't change the slice.
	for i, v := range pow {
		fmt.Printf("2**%d = %d\n", i, v)
	}

	// Use _ to skip the index or value.
	for _, value := range pow {
		fmt.Println(value)
	}

	// Omit the second variable when only the index is needed.
	for i := range pow {
		fmt.Println(i)
	}

	// range can also initialize and fill a slice.
	powers := make([]int, 10)
	for i := range powers {
		powers[i] = 1 << uint(i) // 2**i
	}

	// Skip the index when printing values.
	for _, value := range powers {
		fmt.Printf("%d\n", value)
	}
}

// Print a slice's length, capacity and elements.
func printSlice(s []int) {
	fmt.Printf("len=%d cap=%d %v\n", len(s), cap(s), s)
}

// Print a named slice's length, capacity and elements.
func printSliceNamed(name string, s []int) {
	fmt.Printf("%s len=%d cap=%d %v\n", name, len(s), cap(s), s)
}
