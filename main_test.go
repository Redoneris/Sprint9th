package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Пишите тесты в этом файле
func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name     string
		size     int
		wantSize int
	}{
		{"положительный размер - 100 элементов", 100, 100},
		{"положительный размер - 1 элемент", 1, 1},
		{"положительный размер - 1000 элементов", 1000, 1000},
		{"нулевой размер", 0, 0},
		{"отрицательный размер", -5, 0},
		{"очень большой размер", 10_000_000, 10_000_000},
	}

	for _, v := range tests {
		res := generateRandomElements(v.size)
		assert.Equal(t, v.wantSize, len(res), "длина слайса не соответствует ожидаемой")
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name     string
		nums     []int
		expected int
	}{
		{
			name:     "нормальный слайс с положительными числами",
			nums:     []int{1, 5, 3, 9, 2, 7},
			expected: 9,
		},
		{
			name:     "нормальный слайс с отрицательными числами",
			nums:     []int{-5, -2, -10, -1, -7},
			expected: -1,
		},
		{
			name:     "смешанные положительные и отрицательные",
			nums:     []int{-10, 5, -3, 20, -1, 0},
			expected: 20,
		},

		{
			name:     "слайс с одним элементом (положительный)",
			nums:     []int{42},
			expected: 42,
		},
		{
			name:     "слайс с одним элементом (отрицательный)",
			nums:     []int{-100},
			expected: -100,
		},
		{
			name:     "слайс с одним элементом (ноль)",
			nums:     []int{0},
			expected: 0,
		},

		// Пустые слайсы
		{
			name:     "пустой слайс",
			nums:     []int{},
			expected: 0,
		},
		{
			name:     "nil слайс",
			nums:     nil,
			expected: 0,
		},

		// Специальные случаи
		{
			name:     "все элементы одинаковые",
			nums:     []int{7, 7, 7, 7, 7},
			expected: 7,
		},
		{
			name:     "максимум в начале",
			nums:     []int{100, 50, 25, 10, 5},
			expected: 100,
		},
		{
			name:     "максимум в конце",
			nums:     []int{5, 10, 25, 50, 100},
			expected: 100,
		},
		{
			name:     "максимум в середине",
			nums:     []int{10, 20, 100, 30, 40},
			expected: 100,
		},
		{
			name:     "с большими числами",
			nums:     []int{1000000, 999999, 1000001},
			expected: 1000001,
		},
		{
			name:     "с нулями и отрицательными",
			nums:     []int{0, -1, -2, 0, -5},
			expected: 0,
		},
		{
			name:     "все отрицательные, максимум ближе к нулю",
			nums:     []int{-100, -50, -200, -1, -30},
			expected: -1,
		},
		{
			name:     "очень маленькие отрицательные числа",
			nums:     []int{-1000000, -999999, -1000001},
			expected: -999999,
		},
	}

	for _, v := range tests {
		max := maximum(v.nums)
		assert.Equal(t, v.expected, max, "maximum(%v) = %d, ожидалось %d", v.nums, max, v.expected)
	}
}
