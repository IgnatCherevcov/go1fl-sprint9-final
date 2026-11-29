package main

import (
	"fmt"
	"math"
	"math/rand"
	"sync"
	"time"
)

const (
	SIZE           = 100_000_000
	CHUNKS         = 8
	maxRandomValue = math.MaxInt
)

func generateRandomElements(size int) []int {
	if size <= 0 {
		return []int{}
	}

	elements := make([]int, size)
	for index := range elements {
		elements[index] = rand.Intn(maxRandomValue) + 1
	}
	return elements
}

func maximum(elements []int) int {
	if len(elements) == 0 {
		return 0
	}

	maxValue := elements[0]
	for _, value := range elements[1:] {
		if value > maxValue {
			maxValue = value
		}
	}
	return maxValue
}

func maxChunks(elements []int) int {
	if len(elements) == 0 {
		return 0
	}

	chunkSize := len(elements) / CHUNKS
	chunkMaximums := make([]int, CHUNKS)
	var waitGroup sync.WaitGroup
	waitGroup.Add(CHUNKS)

	for index := 0; index < CHUNKS; index++ {
		start := index * chunkSize
		end := start + chunkSize
		if index == CHUNKS-1 {
			end = len(elements)
		}

		chunkMaximums[index] = elements[0]
		go func(chunkIndex int, chunk []int) {
			defer waitGroup.Done()
			if len(chunk) > 0 {
				chunkMaximums[chunkIndex] = maximum(chunk)
			}
		}(index, elements[start:end])
	}

	waitGroup.Wait()
	return maximum(chunkMaximums)
}

func main() {
	elements := generateRandomElements(SIZE)

	start := time.Now()
	sequentialMaximum := maximum(elements)
	sequentialTime := time.Since(start).Microseconds()

	start = time.Now()
	parallelMaximum := maxChunks(elements)
	parallelTime := time.Since(start).Microseconds()

	fmt.Printf("Максимум в один поток: %d\nВремя: %d мкс\n", sequentialMaximum, sequentialTime)
	fmt.Printf("Максимум в восьми горутинах: %d\nВремя: %d мкс\n", parallelMaximum, parallelTime)
}
