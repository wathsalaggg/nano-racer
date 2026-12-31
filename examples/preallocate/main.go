// Example: append the same numbers, with and without reserving room first.
//
//	go run ./examples/preallocate
package main

import (
	"fmt"
	"slices"

	racer "github.com/wathsalaggg/nano-racer"
)

// Both lanes start with zero items and run exactly the same loop.
// Capacity is the number of items that fit before append needs more memory.
// make([]int, n) is different: it starts with n zero-valued items already
// in the slice, so appending n more items would not do the same job.
func fill(n, capacity int) []int {
	values := make([]int, 0, capacity)
	for i := 0; i < n; i++ {
		values = append(values, i)
	}
	return values
}

func main() {
	const size = 512
	var growing, reserved []int

	// Keep separate results: the lanes run at the same time. Each lap
	// starts fresh, so neither lane reuses memory from its previous lap.
	results := racer.New().
		Lane("grow", func() { growing = fill(size, 0) }).
		Lane("reserve", func() { reserved = fill(size, size) }).
		Laps(1_000).
		Run()

	fmt.Println()
	racer.Print(results)

	// Compare outside the timed laps. Equal checks the values in order,
	// not the amount of spare room left at the end of each slice.
	if len(growing) != size || !slices.Equal(growing, reserved) {
		panic("the lanes produced different sequences")
	}
	fmt.Printf("\nBoth lanes built the same %d numbers, from %d to %d.\n",
		len(growing), growing[0], growing[len(growing)-1])
}
