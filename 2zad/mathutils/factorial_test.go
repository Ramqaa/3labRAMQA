package mathutils

import "testing"

func TestFactorial(t *testing.T) {
	tests := []struct {
		input    int
		expected int
	}{
		{input: 0, expected: 1},
		{input: 1, expected: 1},
		{input: 5, expected: 120},
		{input: -1, expected: 1}, // для отрицательного числа ожидаем 1
	}

	for _, test := range tests {
		actual := Factorial(test.input)
		if actual != test.expected {
			t.Errorf("Factorial(%d) = %d; want %d", test.input, actual, test.expected)
		}
	}
}
