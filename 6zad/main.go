package main

import (
	"fmt"
)

// Функция FindLongestString получает срез строк и возвращает самую длинную строку
func FindLongestString(strings []string) string {
	if len(strings) == 0 {
		return ""
	}

	longest := strings[0]
	for _, str := range strings {
		if len(str) > len(longest) {
			longest = str
		}
	}
	return longest
}

func main() {
	// Создаем срез строк
	fruits := []string{"яблоко", "банан", "Грейфрукт", "Виноград"}

	// Находим самую длинную строку
	longest := FindLongestString(fruits)

	// Выводим результат
	fmt.Printf("Самая длинная строка: %s\n", longest)
}
