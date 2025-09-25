package main

import "fmt"

// Длина строки
func length(s string) int {
	return len(s)
}

func main() {
	str := "Закройте пж лабу!"
	result := length(str)
	fmt.Printf("Длина строки '%s' равна %d\n", str, result)
}
