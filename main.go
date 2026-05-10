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
	// ваш код здесь
	if size <= 0 {
		return nil
	}
	randSlice := make([]int, size)

	src := rand.NewSource((time.Now().Unix()))
	for i := 0; i < size; i++ {
		randSlice[i] = int(src.Int63())
	}
	return randSlice

}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	// ваш код здесь
	if len(data) == 0 {
		return 0
	}
	maxValue := data[0]
	for _, v := range data {
		if v > maxValue {
			maxValue = v
		}
	}
	return maxValue
}

func maxChunks(data []int) int {
	// ваш код здесь
	if len(data) == 0 {
		return 0
	} else if len(data) < 8 {
		return maximum(data)
	}

	maxValues := make([]int, CHUNKS)
	var wg sync.WaitGroup
	var subSlice []int

	for i := 0; i < CHUNKS; i++ {
		wg.Add(1)

		startIndex := i * (len(data) / CHUNKS)
		endIndex := startIndex + len(data)/CHUNKS

		if i == CHUNKS-1 {
			subSlice = data[startIndex:]
		} else {
			subSlice = data[startIndex:endIndex]
		}

		go func(subSlice []int, i int) {
			defer wg.Done()
			maxValues[i] = maximum(subSlice)
		}(subSlice, i)
	}
	wg.Wait()
	return maximum(maxValues)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	// ваш код здесь
	slice := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	// ваш код здесь
	timeStart := time.Now()
	max := maximum(slice)
	timeEnd := time.Now()
	elapsed := time.Duration(timeEnd.Sub(timeStart).Microseconds())
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	// ваш код здесь
	timeStart = time.Now()
	max = maxChunks(slice)
	timeEnd = time.Now()
	elapsed = time.Duration(timeEnd.Sub(timeStart).Microseconds())
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
}
