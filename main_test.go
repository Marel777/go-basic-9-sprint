package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Пишите тесты в этом файле

func TestGenerateRandomElements(t *testing.T) {
	var sl []int
	// Ok
	sl = generateRandomElements(100)
	assert.Len(t, sl, 100)
	// 0 элементов
	sl = generateRandomElements(0)
	assert.Nil(t, sl)
	// Отрицательное количество элементов
	sl = generateRandomElements(-1)
	assert.Nil(t, sl)
}

func TestMaximum(t *testing.T) {
	var res int
	// OK
	res = maximum([]int{0, 1, 2, 3, 4, 5})
	assert.Equal(t, 5, res)
	// nil
	res = maximum(nil)
	assert.Equal(t, 0, res)
	// 0 элеметов
	res = maximum([]int{})
	assert.Equal(t, 0, res)
	// 1 элемент
	res = maximum([]int{100})
	assert.Equal(t, 100, res)
}
