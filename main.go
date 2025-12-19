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

var wg sync.WaitGroup

func generateRandomElements(size int) []int {
	if size <= 0 {
		return nil
	}
	data := make([]int, size)
	for i:= 0; i < size; i++ {
		data[i] = rand.Intn(1000)
	}

	return data
}

func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}

	maxValue := data[0]
	for i := 1; i < len(data); i++ {
		if data[i] > maxValue {
			maxValue = data[i]
		}
	}

	return maxValue
	}


func maxChunks(data []int) int {
	if len(data) == 0 {
        return 0
    }

		chunkMax := make([]int, CHUNKS)

		chunkSize := len(data) / CHUNKS

		for i := 0; i < CHUNKS; i++ {
			start := i * chunkSize
			end := (i + 1) * chunkSize

			if i == CHUNKS -1 {
				end = len(data)
			}

			wg.Add(1)

			go func (i int, subSlice []int)  {
				defer wg.Done()

				res := maximum(subSlice)

				chunkMax[i] = res
			}(i, data[start:end])
		}
		wg.Wait()
		return maximum(chunkMax)
}

func main() {
fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	data := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	start := time.Now()
	max := maximum(data)
	elapsed := time.Since(start).Microseconds()
	fmt.Printf("Максимальное значение: %d\nВремя поиска: %d ms\n\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	start = time.Now()
	max = maxChunks(data)
	elapsed = time.Since(start).Microseconds()
	fmt.Printf("Максимальное значение: %d\nВремя поиска: %d ms\n", max, elapsed)
}