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

// generateRandomElements генерирует слайс случайных положительных чисел заданного размера.
func generateRandomElements(size int) []int {
	if size <= 0 {
		return []int{}
	}

	data := make([]int, size)
	for i := range data {
		data[i] = rand.Int() // положительные числа по умолчанию
	}
	return data
}

// maximum находит максимальное значение в слайсе за один проход.
func maximum(data []int) (int, error) {
	if len(data) == 0 {
		return 0, fmt.Errorf("пустой слайс: невозможно найти максимум")
	}

	max := data[0]
	for i := 1; i < len(data); i++ {
		if data[i] > max {
			max = data[i]
		}
	}
	return max, nil
}

// maxChunks находит максимум, разбивая слайс на части и обрабатывая их параллельно.
func maxChunks(data []int) (int, error) {
	if len(data) == 0 {
		return 0, fmt.Errorf("пустой слайс: невозможно найти максимум")
	}

	chunkSize := len(data) / CHUNKS
	maxValues := make([]int, CHUNKS)
	var wg sync.WaitGroup

	for i := 0; i < CHUNKS; i++ {
		wg.Add(1)
		start := i * chunkSize
		end := start + chunkSize

		// Для последнего куска берём остаток
		if i == CHUNKS-1 {
			end = len(data)
		}

		go func(idx int, slice []int) {
			defer wg.Done()
			max, _ := maximum(slice) // ошибка уже проверена выше
			maxValues[idx] = max
		}(i, data[start:end])
	}

	wg.Wait()

	// Находим максимум среди найденных максимумов
	finalMax := maxValues[0]
	for i := 1; i < len(maxValues); i++ {
		if maxValues[i] > finalMax {
			finalMax = maxValues[i]
		}
	}

	return finalMax, nil
}

func main() {
	fmt.Printf("Генерируем %d целых чисел...\n", SIZE)
	data := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток...")
	start := time.Now()
	max, err := maximum(data)
	if err != nil {
		fmt.Println("Ошибка:", err)
		return
	}
	elapsed := time.Since(start).Microseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d мкс\n\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков...\n", CHUNKS)
	start = time.Now()
	maxParallel, err := maxChunks(data)
	if err != nil {
		fmt.Println("Ошибка:", err)
		return
	}
	elapsedParallel := time.Since(start).Microseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d мкс\n", maxParallel, elapsedParallel)
}
