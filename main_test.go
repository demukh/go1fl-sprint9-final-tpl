package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	t.Run("creates requested number of elements", func(t *testing.T) {
		elements := generateRandomElements(10)
		if len(elements) != 10 {
			t.Fatalf("generateRandomElements(10) returned %d elements, want 10", len(elements))
		}

		for _, element := range elements {
			if element <= 0 {
				t.Fatalf("generated a non-positive value: %d", element)
			}
		}
	})

	for _, size := range []int{0, -1} {
		t.Run("returns empty slice for non-positive size", func(t *testing.T) {
			elements := generateRandomElements(size)
			if len(elements) != 0 {
				t.Fatalf("generateRandomElements(%d) returned %d elements, want 0", size, len(elements))
			}
		})
	}
}

func TestMaximum(t *testing.T) {
	testCases := []struct {
		name string
		data []int
		want int
	}{
		{name: "empty slice", data: []int{}, want: 0},
		{name: "one element", data: []int{42}, want: 42},
		{name: "maximum at the beginning", data: []int{10, 3, 7}, want: 10},
		{name: "maximum in the middle", data: []int{3, 10, 7}, want: 10},
		{name: "maximum at the end", data: []int{3, 7, 10}, want: 10},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := maximum(testCase.data); got != testCase.want {
				t.Errorf("maximum(%v) = %d, want %d", testCase.data, got, testCase.want)
			}
		})
	}
}

func TestMaxChunks(t *testing.T) {
	testCases := []struct {
		name string
		data []int
		want int
	}{
		{name: "empty slice", data: []int{}, want: 0},
		{name: "fewer elements than chunks", data: []int{2, 9, 1}, want: 9},
		{name: "length is not divisible by chunks", data: []int{1, 2, 3, 4, 5, 6, 7, 8, 99}, want: 99},
		{name: "maximum in the first chunk", data: []int{100, 1, 2, 3, 4, 5, 6, 7}, want: 100},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := maxChunks(testCase.data); got != testCase.want {
				t.Errorf("maxChunks(%v) = %d, want %d", testCase.data, got, testCase.want)
			}
		})
	}
}
