package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

const (
	SIZE   = 100_000_000
	CHUNKS = 8
)

// generateRandomElements generates random elements.
func generateRandomElements(size int) []int {
	// ваш код здесь
	if size <= 0 {
		return []int{}
	}

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))

	result := make([]int, size)

	for i := 0; i < size; i++ {
		result[i] = rng.Intn(1_000_000) + 1
	}

	return result
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	// ваш код здесь
	if len(data) == 0 {
		return 0
	}

	if data == nil {
		return 0
	}

	max := data[0]

	for i := 0; i < len(data); i++ {
		if data[i] > max {
			max = data[i]
		}
	}

	return max
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	// ваш код здесь
	if len(data) == 0 {
		return 0
	}

	if len(data) < CHUNKS {
		return maximum(data)
	}

	maxValues := make([]int, CHUNKS)

	chunkSize := len(data) / CHUNKS

	var wg sync.WaitGroup

	for i := 0; i < CHUNKS; i++ {

		start := i * chunkSize
		end := start + chunkSize

		if i == CHUNKS-1 {
			end = len(data)
		}

		wg.Add(1)

		go func(iMax int, slice []int) {
			defer wg.Done()

			if len(slice) == 0 {
				return
			}

			max := maximum(slice)

			// Сохраняем результат
			maxValues[iMax] = max
		}(i, data[start:end])
	}

	wg.Wait()

	globalMax := maximum(maxValues)

	return globalMax
}

func main() {
	fmt.Printf("Генерируем %d целых чисел", SIZE)
	// ваш код здесь
	num := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	// ваш код здесь
	start1 := time.Now()
	max1 := maximum(num)
	elapsed1 := time.Since(start1)

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max1, elapsed1.Microseconds())

	fmt.Printf("Ищем максимальное значение в %d потоков", CHUNKS)
	// ваш код здесь
	start2 := time.Now()
	max2 := maxChunks(num)
	elapsed2 := time.Since(start2)

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max2, elapsed2.Microseconds())
}
