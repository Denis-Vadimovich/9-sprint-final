package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Пишите тесты в этом файле

func TestGenerateRandomElements(t *testing.T) {
	sizes := []int{0, 1, 2, 3, 8, 9, 20, 100, 1000, 100_000, 100_000_000}
	for _, v := range sizes {
		slice := generateRandomElements(v)
		assert.Equal(t, len(slice), v)
	}

	size := -10
	slice1 := generateRandomElements(size)
	assert.Equal(t, len(slice1), 0)

}

func TestMaximum(t *testing.T) {
	slice1 := []int{}
	assert.Equal(t, maximum(slice1), 0)

	slice2 := []int{3, 1, 56, 8, 435, 34, 879, 513, 2, 13, 20, 203, 36, 0, 81, 60}
	assert.Equal(t, maximum(slice2), 879)
}

func TestMaxChunks(t *testing.T) {
	slice1 := []int{}
	assert.Equal(t, maxChunks(slice1), 0)

	slice2 := []int{3, 1, 56, 8, 435, 34, 879, 513, 2, 13, 20, 203, 36, 0, 81, 60}
	assert.Equal(t, maxChunks(slice2), 879)
}
