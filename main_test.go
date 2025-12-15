package main

import (
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name     string
		size     int
		expected int
	}{
		{"Zero size", 0, 0},
		{"Size 1", 1, 1},
		{"Size 10", 10, 10},
		{"Size 100", 100, 100},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := generateRandomElements(tt.size)
			if len(result) != tt.expected {
				t.Errorf("generateRandomElements(%d) = %d, expected %d", tt.size, len(result), tt.expected)
			}
		})
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name     string
		data     []int
		expected int
	}{
		{"Empty slice", []int{}, 0},
		{"Single element", []int{42}, 42},
		{"Multiple elements", []int{1, 2, 3, 4, 5}, 5},
		{"Negative numbers", []int{-10, -5, -1, -20}, -1},
		{"Mixed numbers", []int{-5, 0, 10, 3, -2}, 10},
		{"All same", []int{7, 7, 7, 7}, 7},
		{"Random order", []int{3, 1, 4, 1, 5, 9, 2}, 9},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := maximum(tt.data)
			if result != tt.expected {
				t.Errorf("maximum(%v) = %d, expected %d", tt.data, result, tt.expected)
			}
		})
	}
}

func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name     string
		data     []int
		expected int
	}{
		{"Empty slice", []int{}, 0},
		{"Single element", []int{42}, 42},
		{"Less than chunks", []int{1, 2, 3}, 3},
		{"Exactly chunks", []int{1, 2, 3, 4, 5, 6, 7, 8}, 8},
		{"More than chunks", makeTestSlice(100, 999), 999},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := maxChunks(tt.data)
			if result != tt.expected {
				t.Errorf("maxChunks(%v) = %d, expected %d", tt.data[:min(10, len(tt.data))], result, tt.expected)
			}
		})
	}
}

func TestMaxChunksCorrectness(t *testing.T) {
	for size := 0; size < 1000; size += 100 {
		data := generateRandomElements(size)
		if len(data) == 0 && size == 0 {
			continue
		}

		singleMax := maximum(data)
		multiMax := maxChunks(data)

		if singleMax != multiMax {
			t.Errorf("For size %d: maximum = %d, maxChunks = %d", size, singleMax, multiMax)
		}
	}
}

func makeTestSlice(size int, maxValue int) []int {
	slice := make([]int, size)
	for i := 0; i < size; i++ {
		slice[i] = i + 1
	}
	if size > 0 {
		slice[size-1] = maxValue
	}
	return slice
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
