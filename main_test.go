package main

import (
	"testing"
)

func TestGenerate_SizeZero(t *testing.T) {
	size := 0
	result := generateRandomElements(size)
	if result != nil {
		t.Errorf("Для размера %d ожидался nil, но получен слайс длины %d", size, len(result))
	}
}

func TestGenerate_SizeNegative(t *testing.T) {
	size := -10
	result := generateRandomElements(size)
	if result != nil {
		t.Errorf("Для размера %d ожидался nil, но получен слайс длины %d", size, len(result))
	}
}

func TestGenerate_SizePositive(t *testing.T) {
	size := 100
	result := generateRandomElements(size)

	if result == nil {
		t.Fatal("Ожидался непустой слайс, но получен nil")
	}

	if len(result) != size {
		t.Errorf("Ожидалась длина %d, но получена длина %d", size, len(result))
	}
}

func TestMaximum_EmptySlice(t *testing.T) {
	data := []int{}
	expected := 0
	result := maximum(data)

	if result != expected {
		t.Errorf("Для пустого слайса ожидалось %d, но получено %d", expected, result)
	}
}

func TestMaximum_SingleElement(t *testing.T) {
	data := []int{50}
	expected := 50
	result := maximum(data)

	if result != expected {
		t.Errorf("Для слайса %v ожидалось %d, но получено %d", data, expected, result)
	}
}

func TestMaximum_MultipleElements(t *testing.T) {
	data := []int{10, 5, 99, 22, 1, 99, 0}
	expected := 99
	result := maximum(data)

	if result != expected {
		t.Errorf("Для слайса %v ожидалось %d, но получено %d", data, expected, result)
	}
}
