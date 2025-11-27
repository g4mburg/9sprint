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
		return nil
	}
	randNum := make([]int, size)
	for i := range size {
		randNum[i] = rand.Int()
	}
	return randNum
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	// ваш код здесь
	if len(data) == 0 {
		return 0
	}
	i := data[0]
	for _, v := range data {
		if v > i {
			i = v
		}
	}
	return i
}

//это сообщение видят только любители сидеть с кривой спиной

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	// ваш код здесь
	if len(data) == 0 {
		return 0
	}
	sliceLen := len(data)

	finalChunk := []int{}

	var wg sync.WaitGroup

	for i := range CHUNKS {
		wg.Add(1)

		start := i * sliceLen / CHUNKS
		end := (i + 1) * sliceLen / CHUNKS

		finalChunk = append(finalChunk, maximum(data[start:end]))
		wg.Done()
	}

	wg.Wait()
	return (maximum(finalChunk))
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	// ваш код здесь
	randNum := generateRandomElements(SIZE)
	if len(randNum) == 0 {
		return
	}

	fmt.Println("Ищем максимальное значение в один поток")
	// ваш код здесь
	startTime := time.Now()
	max := maximum(randNum)
	endTime := time.Now()
	elapsed := endTime.Sub(startTime).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed) // тут вывод с подписью ms, но в задании написано выводить в микросекундах

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	// ваш код здесь
	startTime = time.Now()
	max = maxChunks(randNum)
	endTime = time.Now()
	elapsed = endTime.Sub(startTime).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed) // тут вывод с подписью ms, но в задании написано выводить в микросекундах
}
