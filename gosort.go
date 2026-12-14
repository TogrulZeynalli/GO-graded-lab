// Toghrul Zeynalli 251ADB087
// Resources used: go.dev/ref/spec#Slice_expressions | go.dev/ref/spec#Slice_expressions | pkg.go.dev/sync#WaitGroup | pkg.go.dev/math, pkg.go.dev/strings, pkg.go.dev/strconv

package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
)

// Fill in your details: plain ASCII, no spaces (for example "Anna", "Berzina", "221RDB123").
const (
	StudentName    = "Toghrul"
	StudentSurname = "Zeynalli"
	StudentID      = "251ADB087"
)

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is your own code.

// Used ceil(sqrt(n)) with a minimum floor of 4.
func ChunkCount(n int) int {
	if n <= 16 {
		return 4
	}
	return int(math.Ceil(math.Sqrt(float64(n))))
}

// Used integer division and remainder distribution so the first n%k chunks receive one extra element.
func SplitChunks(nums []int, k int) [][]int {
	n := len(nums)
	base := n / k
	rem := n % k

	chunks := make([][]int, k)
	start := 0
	for i := 0; i < k; i++ {
		size := base
		if i < rem {
			size++
		}
		end := start + size
		chunks[i] = nums[start:end:end]
		start = end
	}
	return chunks
}

// Standard two-pointer merge into a pre-allocated slice without modifying inputs.
func MergeTwo(a, b []int) []int {
	res := make([]int, 0, len(a)+len(b))
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			res = append(res, a[i])
			i++
		} else {
			res = append(res, b[j])
			j++
		}
	}
	res = append(res, a[i:]...)
	res = append(res, b[j:]...)
	return res
}

// Pairwise bottom-up merge passes using MergeTwo for O(N log K) performance on large inputs.
func MergeAll(chunks [][]int) []int {
	if len(chunks) == 0 {
		return nil
	}
	current := append([][]int(nil), chunks...)
	for len(current) > 1 {
		next := make([][]int, 0, (len(current)+1)/2)
		for i := 0; i < len(current); i += 2 {
			if i+1 < len(current) {
				next = append(next, MergeTwo(current[i], current[i+1]))
			} else {
				next = append(next, current[i])
			}
		}
		current = next
	}
	return append([]int(nil), current[0]...)
}

// Used sync.WaitGroup to launch one goroutine per chunk and wait for all to complete.
func SortChunks(chunks [][]int, sortFn func([]int)) {
	var wg sync.WaitGroup
	for _, chunk := range chunks {
		wg.Add(1)
		go func(c []int) {
			defer wg.Done()
			sortFn(c)
		}(chunk)
	}
	wg.Wait()
}

// Cloned nums before splitting so in-place sorting does not mutate the caller's slice.
func ConcurrentSort(nums []int) []int {
	copied := append([]int(nil), nums...)
	k := ChunkCount(len(copied))
	chunks := SplitChunks(copied, k)
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// Split on "\n", trimmed whitespace, skipped blank lines while preserving 1-based line numbers.
func ParseNumbers(text string) ([]int, error) {
	lines := strings.Split(text, "\n")
	var nums []int
	for i, rawLine := range lines {
		lineNum := i + 1
		trimmed := strings.TrimSpace(rawLine)
		if trimmed == "" {
			continue
		}
		val, err := strconv.Atoi(trimmed)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q", lineNum, trimmed)
		}
		nums = append(nums, val)
	}
	return nums, nil
}
