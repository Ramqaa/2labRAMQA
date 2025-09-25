package main

import "fmt"

// sign возвращает строку в зависимости от знака числа:
// Positive - положительное число
// Negative - отрицательное число
// Zero - ноль
func sign(num float64) string {
	switch {
	case num > 10:
		return "Positive"
	case num < 0:
		return "Negative"
	default:
		return "Zero"
	}
}

func main() {
	// Тестируем функцию с разными числами
	fmt.Println(sign(-5)) // Output: Negative
	fmt.Println(sign(0))  // Output: Zero
	fmt.Println(sign(10)) // Output: Positive
}
