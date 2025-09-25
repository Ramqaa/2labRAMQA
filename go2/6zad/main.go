package main

import "fmt"

// Function to compute the average of two integers
func average(x, y int) float64 {
	return float64(x+y) / 2.0
}

func main() {
	x := 10
	y := 30

	avg := average(x, y)
	fmt.Printf("Среднее значение чисел %d и %d: %.2f\n", x, y, avg)
}
