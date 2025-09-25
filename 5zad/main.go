package main

import "fmt"

func main() {
	// Создаем массив и формируем срез из первых четырех элементов
	array := [...]int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	slice := array[:4]

	// Печать первоначального состояния среза
	fmt.Println("Первоначальный срез:", slice)

	// Добавляем элемент в конец среза
	newElement := 11
	slice = append(slice, newElement)
	fmt.Println("Срез после добавления элемента:", slice)

	// Удаляем третий элемент (элемент с индексом 2)
	indexToRemove := 2
	slice = append(slice[:indexToRemove], slice[indexToRemove+1:]...)
	fmt.Println("Срез после удаления третьего элемента:", slice)

	// Удаляем первый элемент (элемент с индексом 0)
	firstIndexToRemove := 0
	slice = append(slice[:firstIndexToRemove], slice[firstIndexToRemove+1:]...)
	fmt.Println("Срез после удаления первого элемента:", slice)
}
