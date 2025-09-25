package main

import "fmt"

// Структура Rectangl-прямоугольник с шириной и высотой
type Rectangle struct {
	width  float64
	height float64
}

// Метод Area вычисляет площадь прямоугольника
func (rect Rectangle) Area() float64 {
	return rect.width * rect.height
}

func main() {
	// Создаем экземпляр прямоугольника
	myRect := Rectangle{
		width:  5.0,
		height: 4.0,
	}

	// Рассчитываем и выводим площадь
	fmt.Printf("Площадь прямоугольника: %.2f\n", myRect.Area())
}
