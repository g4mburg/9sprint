package main

import (
	"testing"
)

func TestGenerateRandomElementsNoName(t *testing.T) {
	tests := []struct {
		size        int
		expectNil   bool
		expectedLen int
	}{
		{0, true, 0},
		{-10, true, 0},
		{100, false, 100},
	}

	for _, tt := range tests {
		result := generateRandomElements(tt.size)

		if tt.expectNil {
			if result != nil {
				t.Errorf("Для размера %d ожидался nil, но получен слайс длины %d", tt.size, len(result))
			}
		} else {
			if result == nil {
				t.Fatalf("Для размера %d ожидался непустой слайс, но получен nil", tt.size)
			}
			if len(result) != tt.expectedLen {
				t.Errorf("Для размера %d ожидалась длина %d, получена %d", tt.size, tt.expectedLen, len(result))
			}
		}
	}
}

func TestMaximumNoName(t *testing.T) {
	tests := []struct {
		data     []int
		expected int
	}{
		{[]int{}, 0},
		{[]int{50}, 50},
		{[]int{10, 5, 22, 99}, 99},
		{[]int{99, 5, 22, 10}, 99},
		{[]int{-10, -5, -99}, -5},
	}

	for _, tt := range tests {
		result := maximum(tt.data)
		if result != tt.expected {
			t.Errorf("Для данных %v ожидалось %d, получено %d", tt.data, tt.expected, result)
		}
	}
}

func TestMaxChunksNoName(t *testing.T) {
	tests := []struct {
		data     []int
		expected int
	}{
		{[]int{}, 0},
		{[]int{50}, 50},
		{[]int{10, 5, 22, 1, 0, 99, 33, 44}, 99},
		{generateRandomElements(10000), 0},
	}

	for _, tt := range tests {
		expected := tt.expected
		data := tt.data

		if len(data) == 10000 && expected == 0 {
			expected = maximum(data)
		}

		result := maxChunks(data)

		if result != expected {
			displayData := data
			if len(data) > 10 {
				displayData = data[:10]
			}
			t.Errorf("Для данных %v... (длина %d) ожидалось %d, получено %d", displayData, len(data), expected, result)
		}
	}
}
