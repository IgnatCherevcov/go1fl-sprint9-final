package main

import (
	"fmt"
	"math/rand"
	"reflect"
	"sort"
	"sync"
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	for _, size := range []int{-10, -1, 0, 1, 7, 8, 9, 1000} {
		t.Run(fmt.Sprintf("size_%d", size), func(t *testing.T) {
			elements := generateRandomElements(size)
			wantSize := size
			if wantSize < 0 {
				wantSize = 0
			}
			if len(elements) != wantSize {
				t.Fatalf("length = %d, want %d", len(elements), wantSize)
			}
			for index, value := range elements {
				if value <= 0 || value > maxRandomValue {
					t.Fatalf("elements[%d] = %d: outside 1..%d", index, value, maxRandomValue)
				}
			}
		})
	}
}

func TestMaximum(t *testing.T) {
	maxInt := int(^uint(0) >> 1)
	minInt := -maxInt - 1
	cases := []struct {
		name     string
		elements []int
		want     int
	}{
		{"nil", nil, 0},
		{"empty", []int{}, 0},
		{"single", []int{42}, 42},
		{"single zero", []int{0}, 0},
		{"single negative", []int{-42}, -42},
		{"maximum first", []int{10, 3, 2, 1}, 10},
		{"maximum last", []int{1, 3, 2, 10}, 10},
		{"maximum middle", []int{1, 10, 2}, 10},
		{"duplicates", []int{7, 7, 7}, 7},
		{"negative values", []int{-8, -2, -15, -3}, -2},
		{"mixed signs", []int{-8, 0, 12, -3}, 12},
		{"minimum integer", []int{minInt, minInt}, minInt},
		{"integer limits", []int{minInt, 0, maxInt}, maxInt},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for name, find := range map[string]func([]int) int{
				"maximum": maximum, "maxChunks": maxChunks,
			} {
				t.Run(name, func(t *testing.T) {
					before := make([]int, len(tc.elements))
					copy(before, tc.elements)
					if got := find(tc.elements); got != tc.want {
						t.Fatalf("maximum = %d, want %d", got, tc.want)
					}
					for index := range before {
						if tc.elements[index] != before[index] {
							t.Fatal("input was modified")
						}
					}
				})
			}
		})
	}
}

func TestMaxChunksEveryPosition(t *testing.T) {
	for _, size := range []int{1, 2, 7, 8, 9, 15, 16, 17, 31, 64, 65} {
		t.Run(fmt.Sprintf("size_%d", size), func(t *testing.T) {
			for peakIndex := 0; peakIndex < size; peakIndex++ {
				elements := make([]int, size)
				for index := range elements {
					elements[index] = -100
				}
				elements[peakIndex] = -1
				if got := maxChunks(elements); got != -1 {
					t.Fatalf("peak at index %d: maximum = %d, want -1", peakIndex, got)
				}
			}
		})
	}
}

func TestMaxChunksAgainstSortedData(t *testing.T) {
	random := rand.New(rand.NewSource(42))
	for _, size := range []int{10, 63, 127, 1000, 10003} {
		t.Run(fmt.Sprintf("size_%d", size), func(t *testing.T) {
			elements := make([]int, size)
			for index := range elements {
				elements[index] = random.Intn(20001) - 10000
			}
			before := append([]int(nil), elements...)
			sorted := append([]int(nil), elements...)
			sort.Ints(sorted)
			want := sorted[len(sorted)-1]
			if got := maxChunks(elements); got != want {
				t.Fatalf("maximum = %d, want %d", got, want)
			}
			if !reflect.DeepEqual(elements, before) {
				t.Fatal("input was modified")
			}
		})
	}
}

func TestMaxChunksConcurrentCalls(t *testing.T) {
	elements := []int{-20, -19, -18, -17, -16, -15, -14, -13, -1}
	var waitGroup sync.WaitGroup
	for index := 0; index < 16; index++ {
		waitGroup.Add(1)
		go func() {
			defer waitGroup.Done()
			if got := maxChunks(elements); got != -1 {
				t.Errorf("maximum = %d, want -1", got)
			}
		}()
	}
	waitGroup.Wait()
}
