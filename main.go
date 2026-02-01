package main

import (
	"errors"
	"fmt"
	"log"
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
	if size <= 0 {
		log.Println(errors.New("invalid array size"))
		return nil
	}
	src := rand.New(rand.NewSource(time.Now().UnixNano()))
	data := make([]int, size) // capacity = length
	for i := 0; i < size; i++ {
		data[i] = src.Int()
	}
	return data
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	if data == nil {
		log.Println(errors.New("nil slice given"))
		return 0
	}
	if len(data) == 0 {
		log.Println(errors.New("invalid slice size"))
		return 0
	}
	if len(data) == 1 {
		return data[0]
	}
	var max int = data[0]
	for _, i := range data {
		if i > max {
			max = i
		}
	}
	return max
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	var wg sync.WaitGroup
	// Слайс с максимальными элементами каждой go routine
	dataChunksMax := make([]int, CHUNKS) // capacity = length
	for i := 0; i < CHUNKS; i++ {
		wg.Add(1)
		sliceSize := SIZE / CHUNKS
		go func() {
			// разные элементы слайса, гонки быть не должно
			// слайс не изменяется в размере и нет функции append
			dataChunksMax[i] = maximum(data[sliceSize*i : sliceSize*i+sliceSize])
			wg.Done()
		}()
	}
	wg.Wait()
	max := maximum(dataChunksMax)
	return max
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	data := generateRandomElements(SIZE)
	if data == nil {
		return
	}

	fmt.Println("Ищем максимальное значение в один поток")
	start := time.Now()
	max := maximum(data)
	elapsed := time.Since(start).Microseconds()
	// по заданию:
	// Время нахождения максимумов измеряйте в Микросекундах.
	// При этом в заготовке для вывода на экран
	// время поиска указано в ms (milliseconds)
	// Поправил обозначение времени при выводе на экран на μs - микросекунды
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d μs\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	start = time.Now()
	max2 := maxChunks(data)
	elapsed = time.Since(start).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d μs\n", max2, elapsed)
}
