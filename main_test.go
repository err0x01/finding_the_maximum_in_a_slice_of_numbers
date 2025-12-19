package main

import (
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	size := 10
	data := generateRandomElements(size)

	if len(data) != size {
		t.Errorf("Ожидали длину %d, получили %d", size, len(data))
	}

	if res := generateRandomElements(0); res != nil {
		t.Errorf("Для размера 0 ожидали nil, получили %v", res)
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		expected int
	}{
		{"Обычный список", []int{1, 5, 2, 8, 3}, 8},
		{"Один элемент", []int{42}, 42},
		{"Пустой список", []int{}, 0},
		{"Отрицательные числа", []int{-10, -5, -20}, -5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := maximum(tt.input)
			if result != tt.expected {
				t.Errorf("%s: ожидали %d, получили %d", tt.name, tt.expected, result)
			}
		})
	}
}

func TestMaxChunks(t *testing.T) {
	data := []int{10, 20, 100, 40, 50, 60, 70, 80}
	
	expected := 100
	result := maxChunks(data)

	if result != expected {
		t.Errorf("Многопоточный поиск выдал %d, а мы ожидали %d", result, expected)
	}
}