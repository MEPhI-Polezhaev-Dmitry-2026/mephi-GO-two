package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	for _, tc := range []struct {
		name    string
		size    int
		wantLen int
	}{
		{"negative size", -1, 0},
		{"zero size", 0, 0},
		{"one element", 1, 1},
		{"many elements", 100, 100},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := generateRandomElements(tc.size)
			if len(got) != tc.wantLen {
				t.Fatalf("length = %d, want %d", len(got), tc.wantLen)
			}
			for i, value := range got {
				if value <= 0 {
					t.Errorf("element %d = %d, want a positive number", i, value)
				}
			}
		})
	}
}

func TestMaximum(t *testing.T) {
	testMaxFinder(t, maximum)
}

func TestMaxChunks(t *testing.T) {
	testMaxFinder(t, maxChunks)
}

func testMaxFinder(t *testing.T, findMax func([]int) int) {
	t.Helper()
	for _, tc := range []struct {
		name   string
		values []int
		want   int
	}{
		{"nil slice", nil, 0},
		{"empty slice", []int{}, 0},
		{"one element", []int{5}, 5},
		{"maximum first", []int{9, 2, 1}, 9},
		{"repeated maximum", []int{1, 7, 2, 7}, 7},
		{"eight negative values", []int{-8, -7, -6, -5, -4, -3, -2, -1}, -1},
		{"maximum in remainder", []int{1, 4, 2, 3, 6, 8, 5, 7, 99}, 99},
		{"maximum inside chunk", []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 99, 11, 12, 13, 14, 15, 16}, 99},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := findMax(tc.values); got != tc.want {
				t.Errorf("maximum of %v = %d, want %d", tc.values, got, tc.want)
			}
		})
	}
}
