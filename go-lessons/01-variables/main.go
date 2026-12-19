package main

import "fmt"

const programName = "Go variables"

func main() {
	fmt.Println(programName)

	// Explicit variable declarations.
	var score int = 100
	var name string = "Basel"
	var active bool = true

	// Short declarations infer the type and are the common local style.
	rate := 1.25
	count := 3

	fmt.Println(score, name, active, rate, count)

	// Constants are fixed values; they are not variables.
	const pi = 3.141592653589793
	fmt.Println("pi:", pi)

	// Conversion is explicit in Go.
	average := float64(score) / float64(count)
	fmt.Printf("average: %.2f\n", average)

	// Variables live in a scope. This block is intentionally separate.
	{
		message := "only inside this block"
		fmt.Println(message)
	}

	// "message" is not available outside the block above.

	var answer int
	fmt.Println("zero value of int:", answer)
}
