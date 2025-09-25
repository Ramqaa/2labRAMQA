package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	// Запрашиваем ввод числа у пользователя
	fmt.Print("Введите число: ")
	input, _ := reader.ReadString('\n')

	// Удаляем символ новой строки
	input = strings.TrimSpace(input)

	// Преобразуем введённое значение в число
	number, err := strconv.Atoi(input)
	if err != nil {
		fmt.Println("Ошибка преобразования числа.")
		return
	}

	// Проверяем чётность числа
	if number%2 == 0 {
		fmt.Printf("%d - чётное число.\n", number)
	} else {
		fmt.Printf("%d - нечётное число.\n", number)
	}
}
