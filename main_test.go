package main

import (
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name     string
		size     int
		wantLen  int
		wantZero bool // если true, проверяем, что все элементы == 0 (для size <= 0)
	}{
		{
			name:     "size 0",
			size:     0,
			wantLen:  0,
			wantZero: true,
		},
		{
			name:     "size negative",
			size:     -5,
			wantLen:  0,
			wantZero: true,
		},
		{
			name:     "size positive",
			size:     5,
			wantLen:  5,
			wantZero: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := generateRandomElements(tt.size)
			if len(result) != tt.wantLen {
				t.Errorf("generateRandomElements(%d): got len=%d, want len=%d",
					tt.size, len(result), tt.wantLen)
			}

			if tt.wantZero && len(result) > 0 {
				for _, v := range result {
					if v != 0 { // на практике не случится, но для полноты проверки
						t.Error("expected all zeros for size <= 0")
					}
				}
			}

			if !tt.wantZero {
				for _, v := range result {
					if v < 0 {
						t.Error("all values must be positive")
					}
				}
			}
		})
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{
			name: "empty slice",
			data: []int{},
			want: 0,
		},
		{
			name: "single element",
			data: []int{42},
			want: 42,
		},
		{
			name: "multiple elements",
			data: []int{1, 5, 3, 9, 2},
			want: 9,
		},
		{
			name: "all same values",
			data: []int{7, 7, 7},
			want: 7,
		},
		{
			name: "descending order",
			data: []int{10, 8, 6, 4, 2},
			want: 10,
		},
		{
			name: "ascending order",
			data: []int{1, 3, 5, 7, 9},
			want: 9,
		},
		{
			name: "one large value",
			data: []int{1, 1, 1, 1000, 1},
			want: 1000,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maximum(tt.data)
			if got != tt.want {
				t.Errorf("maximum(%v) = %d, want %d", tt.data, got, tt.want)
			}
		})
	}
}

func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{
			name: "empty slice",
			data: []int{},
			want: 0,
		},
		{
			name: "single element",
			data: []int{42},
			want: 42,
		},
		{
			name: "multiple elements",
			data: []int{1, 5, 3, 9, 2},
			want: 9,
		},
		{
			name: "all same values",
			data: []int{7, 7, 7, 7, 7},
			want: 7,
		},
		{
			name: "large dataset",
			data: []int{1, 100, 50, 75, 25, 90, 60, 80, 40, 30},
			want: 100,
		},
		{
			name: "two chunks, max in first",
			data: []int{10, 5, 1, 2, 3},
			want: 10,
		},
		{
			name: "two chunks, max in second",
			data: []int{1, 2, 3, 20, 15},
			want: 20,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maxChunks(tt.data)
			if got != tt.want {
				t.Errorf("maxChunks(%v) = %d, want %d", tt.data, got, tt.want)
			}
		})
	}
}
