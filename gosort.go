// Ulvi Mammadli  251ADB078
// Resources used: ChatGPT (code review): https://chatgpt.com/share/6b1987cc-bef0-83eb-925f-088a0a84dfda; Graded lab instructions.
package main

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
)

// Fill in your details: plain ASCII, no spaces (for example "Anna", "Berzina", "221RDB123").
const (
	StudentName    = "Ulvi"
	StudentSurname = "Mammadli"
	StudentID      = "251ADB078"
)

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is your own code.

// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.                              (grade 4)
// -----------------------------
// AI (ChatGPT): prompt "Check if everything looks good."
// Link: https://chatgpt.com/share/6b1987cc-bef0-83eb-925f-088a0a84dfda
// Reviewed correctness, edge cases and performance.
// No implementation changes were made.
// -----------------------------

func ChunkCount(n int) int {
	if n <= 16 {
		return 4
	}

	chunks := 5
	for chunks <= (n-1)/chunks {
		chunks++
	}
	return chunks
}

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  (grade 5)
// -----------------------------
// AI (ChatGPT): prompt "Check if everything looks good."
// Link: https://chatgpt.com/share/6b1987cc-bef0-83eb-925f-088a0a84dfda
// Reviewed correctness, edge cases and performance.
// No implementation changes were made.
// -----------------------------

func SplitChunks(nums []int, k int) [][]int {
	chunks := make([][]int, k)
	baseSize := len(nums) / k
	extra := len(nums) % k
	start := 0

	for i := range chunks {
		size := baseSize
		if i < extra {
			size++
		}
		end := start + size
		chunks[i] = nums[start:end]
		start = end
	}
	return chunks
}

// MergeTwo merges two sorted slices into one new sorted slice.        (grade 6)
// -----------------------------
// AI (ChatGPT): prompt "Check if everything looks good."
// Link: https://chatgpt.com/share/6b1987cc-bef0-83eb-925f-088a0a84dfda
// Reviewed correctness, edge cases and performance.
// No implementation changes were made.
// -----------------------------

func MergeTwo(a, b []int) []int {
	merged := make([]int, 0, len(a)+len(b))
	i, j := 0, 0

	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			merged = append(merged, a[i])
			i++
		} else {
			merged = append(merged, b[j])
			j++
		}
	}
	merged = append(merged, a[i:]...)
	merged = append(merged, b[j:]...)
	return merged
}

// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7)
// -----------------------------
// AI (ChatGPT): prompt "Check if everything looks good."
// Link: https://chatgpt.com/share/6b1987cc-bef0-83eb-925f-088a0a84dfda
// Reviewed correctness, edge cases and performance.
// No implementation changes were made.
// -----------------------------

func MergeAll(chunks [][]int) []int {
	if len(chunks) == 0 {
		return nil
	}

	for len(chunks) > 1 {
		next := make([][]int, 0, (len(chunks)+1)/2)
		for i := 0; i < len(chunks); i += 2 {
			if i+1 < len(chunks) {
				next = append(next, MergeTwo(chunks[i], chunks[i+1]))
			} else {
				next = append(next, chunks[i])
			}
		}
		chunks = next
	}
	return chunks[0]
}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
// -----------------------------
// AI (ChatGPT): prompt "Check if everything looks good."
// Link: https://chatgpt.com/share/6b1987cc-bef0-83eb-925f-088a0a84dfda
// Reviewed correctness, edge cases and performance.
// No implementation changes were made.
// -----------------------------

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

// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll.
// nums itself must not change.                                        (grade 9)
// -----------------------------
// AI (ChatGPT): prompt "Check if everything looks good."
// Link: https://chatgpt.com/share/6b1987cc-bef0-83eb-925f-088a0a84dfda
// Reviewed correctness, edge cases and performance.
// No implementation changes were made.
// -----------------------------

func ConcurrentSort(nums []int) []int {
	sortable := make([]int, len(nums))
	copy(sortable, nums)

	count := ChunkCount(len(sortable))
	chunks := SplitChunks(sortable, count)
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
// -----------------------------
// AI (ChatGPT): prompt "Check if everything looks good."
// Link: https://chatgpt.com/share/6b1987cc-bef0-83eb-925f-088a0a84dfda
// Reviewed correctness, edge cases and performance.
// No implementation changes were made.
// -----------------------------

func ParseNumbers(text string) ([]int, error) {
	var numbers []int

	for i, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		n, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q", i+1, line)
		}
		numbers = append(numbers, n)
	}

	return numbers, nil
}
