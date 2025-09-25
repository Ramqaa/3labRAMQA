// main.go
package main

import (
	"fmt"

	"ram/stringutils"
)

func main() {
	originalStr := "Зачтите лабу пж"
	reversedStr := stringutils.Reverse(originalStr)
	fmt.Printf("Исходная строка: %s\nПеревёрнутая строка: %s\n", originalStr, reversedStr)
}
