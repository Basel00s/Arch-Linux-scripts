package main

import "fmt"

func divide(a, b int) (quotient, remainder int, err string) {
	if b == 0 {
		return 0, 0, "division by zero"
	}
	return a / b, a % b, ""
}

func increment(value *int) {
	*value++
}

func makeMultiplier(factor int) func(int) int {
	return func(value int) int {
		return value * factor
	}
}

func main() {
	quotient, remainder, err := divide(17, 5)
	fmt.Println(quotient, remainder, err)

	number := 10
	increment(&number)
	fmt.Println("incremented:", number)

	double := makeMultiplier(2)
	triple := makeMultiplier(3)
	fmt.Println(double(8), triple(8))
}
