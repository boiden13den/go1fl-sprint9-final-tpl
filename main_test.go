package main

import (
	"testing"
)

// generateRandomElements tests

func TestGenerateRandomElements_ZeroSize(t *testing.T) {
	data := generateRandomElements(0)
	if len(data) != 0 {
		t.Errorf("expected empty slice, got length %d", len(data))
	}
}

func TestGenerateRandomElements_NegativeSize(t *testing.T) {
	data := generateRandomElements(-1)
	if len(data) != 0 {
		t.Errorf("expected empty slice for negative size, got length %d", len(data))
	}
}

func TestGenerateRandomElements_SizeOne(t *testing.T) {
	data := generateRandomElements(1)
	if len(data) != 1 {
		t.Errorf("expected length 1, got %d", len(data))
	}
	if data[0] < 0 {
		t.Errorf("expected non-negative number, got %d", data[0])
	}
}

func TestGenerateRandomElements_SizeTen(t *testing.T) {
	data := generateRandomElements(10)
	if len(data) != 10 {
		t.Errorf("expected length 10, got %d", len(data))
	}
	for i, val := range data {
		if val < 0 {
			t.Errorf("expected non-negative number at index %d, got %d", i, val)
		}
	}
}

// maximum tests

func TestMaximum_EmptySlice(t *testing.T) {
	result := maximum([]int{})
	if result != 0 {
		t.Errorf("expected 0 for empty slice, got %d", result)
	}
}

func TestMaximum_SingleElement(t *testing.T) {
	result := maximum([]int{42})
	if result != 42 {
		t.Errorf("expected 42, got %d", result)
	}
}

func TestMaximum_TwoElements(t *testing.T) {
	result := maximum([]int{1, 2})
	if result != 2 {
		t.Errorf("expected 2, got %d", result)
	}
}

func TestMaximum_DescendingOrder(t *testing.T) {
	result := maximum([]int{10, 9, 8, 7, 6})
	if result != 10 {
		t.Errorf("expected 10, got %d", result)
	}
}

func TestMaximum_AscendingOrder(t *testing.T) {
	result := maximum([]int{1, 2, 3, 4, 5})
	if result != 5 {
		t.Errorf("expected 5, got %d", result)
	}
}

func TestMaximum_AllSameValues(t *testing.T) {
	result := maximum([]int{7, 7, 7, 7})
	if result != 7 {
		t.Errorf("expected 7, got %d", result)
	}
}

func TestMaximum_LargeValue(t *testing.T) {
	result := maximum([]int{1, 100, 2, 50, 999, 3})
	if result != 999 {
		t.Errorf("expected 999, got %d", result)
	}
}

// maxChunks tests

func TestMaxChunks_EmptySlice(t *testing.T) {
	result := maxChunks([]int{})
	if result != 0 {
		t.Errorf("expected 0 for empty slice, got %d", result)
	}
}

func TestMaxChunks_SingleElement(t *testing.T) {
	result := maxChunks([]int{42})
	if result != 42 {
		t.Errorf("expected 42, got %d", result)
	}
}

func TestMaxChunks_SmallSlice(t *testing.T) {
	// slice smaller than CHUNKS
	result := maxChunks([]int{3, 1, 4, 1, 5, 9, 2})
	if result != 9 {
		t.Errorf("expected 9, got %d", result)
	}
}

func TestMaxChunks_CompareWithMaximum(t *testing.T) {
	data := []int{10, 20, 30, 40, 50, 60, 70, 80, 90, 100}
	expected := maximum(data)
	result := maxChunks(data)
	if result != expected {
		t.Errorf("expected %d (from maximum), got %d", expected, result)
	}
}

func TestMaxChunks_LargeDataCompare(t *testing.T) {
	// generate a slice with known values
	data := make([]int, 1000)
	for i := range data {
		data[i] = i * 2 // even numbers, max = 1998
	}
	expected := maximum(data)
	result := maxChunks(data)
	if result != expected {
		t.Errorf("expected %d (from maximum), got %d", expected, result)
	}
}

func TestMaxChunks_AllSameValues(t *testing.T) {
	data := make([]int, 100)
	for i := range data {
		data[i] = 5
	}
	result := maxChunks(data)
	if result != 5 {
		t.Errorf("expected 5, got %d", result)
	}
}
