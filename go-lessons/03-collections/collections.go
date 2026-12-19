package main

import "fmt"

func sum(values []int) int {
	total := 0
	for _, value := range values {
		total += value
	}
	return total
}

func main() {
	// Fixed-length array.
	var primes [3]int = [3]int{2, 3, 5}
	fmt.Println("array:", primes)

	// Slice: a dynamic view over backing array data.
	numbers := []int{10, 20, 30, 40}
	numbers = append(numbers, 50)
	fmt.Println("slice:", numbers, "sum:", sum(numbers))
	fmt.Println("slice segment:", numbers[1:4])

	// Maps store key/value pairs.
	counts := map[string]int{"apple": 2, "banana": 5}
	counts["orange"] = 3

	value, exists := counts["pear"]
	fmt.Println("pear:", value, exists)
	delete(counts, "banana")

	for key, value := range counts {
		fmt.Printf("%s = %d\n", key, value)
	}

	copied := append([]int(nil), numbers...)
	copied[0] = -1
	fmt.Println("original:", numbers)
	fmt.Println("copied:", copied)
}
