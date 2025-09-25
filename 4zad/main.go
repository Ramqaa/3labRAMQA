package main

import "fmt"

func main() {
	// Создаем массив из 5 элементов
	arr := make([]int, 5)

	// Заполняем массив значениями
	for i := 0; i < len(arr); i++ {
		arr[i] = i + 1 // заполним массив последовательностью 1, 2, 3, 4, 5
	}

	// Выводим массив на экран
	fmt.Println("Массив:")
	for i, val := range arr {
		fmt.Printf("arr[%d]: %d\n", i, val)
	}
}
