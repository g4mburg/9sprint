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
		fmt.Println("неверное значение SIZE")
		return nil
	}
	randNum := make([]int, size)
	for i := range size {
		randNum[i] = rand.Intn(100)
	}
	return randNum
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	// ваш код здесь
	if len(data) == 0 {
		fmt.Println("слайс пуст")
		return 0
	}
	i := 0
	for _, v := range data {
		if v > i {
			i = v
		}
	}
	return i
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	// ваш код здесь
	var chunks [][]int
	if len(data) == 0 {
		fmt.Println("слайс пуст")
		return 0
	}
	sliceLen := len(data)

	for i := range CHUNKS {
		start := i * sliceLen / CHUNKS
		end := (i + 1) * sliceLen / CHUNKS

		chunks = append(chunks, data[start:end])
	}

	x := 0
	var wg sync.WaitGroup
	var mu sync.Mutex
	for _, v := range chunks {
		if len(v) == 0 {
			continue
		}
		wg.Add(1)
		go func(oneChunk []int) {
			defer wg.Done()
			i := maximum(oneChunk)
			mu.Lock()
			if i > x {
				x = i
			}
			mu.Unlock()
		}(v)
	}
	wg.Wait()
	return x
}

func main() {
	fmt.Printf("Генерируем %d целых чисел", SIZE)
	// ваш код здесь
	randNum := generateRandomElements(SIZE)
	if len(randNum) == 0 {
		fmt.Println("слайс пуст")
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
