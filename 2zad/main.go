// main.go
package main

import (
	"bufio"
	"fmt"
	"os"
	"ram/mathutils" // локальный импорт пакета
	"strconv"
	"strings"
)

func main() {
	// Чтение ввода пользователя
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Введите число для вычисления факториала: ")
	textInput, _ := reader.ReadString('\n') // читаем строку до первого символа новой строки

	// Конвертируем введённый текст в целое число
	number, err := strconv.Atoi(strings.TrimSpace(textInput))
	if err != nil {
		fmt.Println("Ошибка: неправильное число")
		os.Exit(1)
	}

	// Вычисляем факториал
	result := mathutils.Factorial(number)

	// Выводим результат
	fmt.Printf("Факториал числа %d равен %d\n", number, result)
}
