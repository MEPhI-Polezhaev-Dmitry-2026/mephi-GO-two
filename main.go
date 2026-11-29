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

func generateRandomElements(size int) []int {
	if size <= 0 {
		return []int{}
	}
	values := make([]int, size)
	for i := range values {
		values[i] = rand.Intn(size) + 1
	}
	return values
}

func maximum(values []int) int {
	if len(values) == 0 {
		return 0
	}
	largest := values[0]
	for _, value := range values[1:] {
		if value > largest {
			largest = value
		}
	}
	return largest
}

func maxChunks(values []int) int {
	if len(values) == 0 {
		return 0
	}
	workers := min(CHUNKS, len(values))
	chunkSize := len(values) / workers
	maxima := make([]int, workers)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		start := i * chunkSize
		end := start + chunkSize
		if i == workers-1 {
			end = len(values)
		}
		wg.Add(1)
		go func(index int, chunk []int) {
			defer wg.Done()
			maxima[index] = maximum(chunk)
		}(i, values[start:end])
	}
	wg.Wait()
	return maximum(maxima)
}

func main() {
	values := generateRandomElements(SIZE)

	start := time.Now()
	sequentialMax := maximum(values)
	sequentialTime := time.Since(start).Microseconds()

	start = time.Now()
	parallelMax := maxChunks(values)
	parallelTime := time.Since(start).Microseconds()

	fmt.Printf("Последовательный поиск: максимум %d, время %d мкс\n", sequentialMax, sequentialTime)
	fmt.Printf("Параллельный поиск (%d горутин): максимум %d, время %d мкс\n", CHUNKS, parallelMax, parallelTime)
}
