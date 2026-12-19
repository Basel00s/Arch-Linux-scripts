package main

import "fmt"

func classify(n int) string {
	switch {
	case n < 0:
		return "negative"
	case n == 0:
		return "zero"
	case n%2 == 0:
		return "positive even"
	default:
		return "positive odd"
	}
}

func main() {
	for i := 0; i < 5; i++ {
		fmt.Println(i, classify(i))
	}

	labels := []string{"alpha", "beta", "gamma"}
	for index, value := range labels {
		fmt.Printf("%d: %s\n", index, value)
	}

	n := 5
	for n > 0 {
		n--
	}
	fmt.Println("countdown reached:", n)

	day := "Monday"
	switch day {
	case "Saturday", "Sunday":
		fmt.Println("weekend")
	default:
		fmt.Println("weekday")
	}
}
