// Duru Karaagac 251ADB089
// Resources used: i added the comments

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
	StudentName    = "Duru"
	StudentSurname = "Karaagac"
	StudentID      = "251ADB089"
)

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is your own code.

// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.                              (grade 4)
func ChunkCount(n int) int {
	// TODO
	count := int(math.Ceil(math.Sqrt(float64(n)))) //this calc the square root and round it up.

	if count < 4 { //there must be at least 4 chunks
		return 4
	}
	return count
}

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  (grade 5)
func SplitChunks(nums []int, k int) [][]int {
	// TODO
	chunks := make([][]int, k)

	baseSize := len(nums) / k
	remainder := len(nums) % k
	start := 0

	for i := 0; i < k; i++ {
		size := baseSize

		if i < remainder { //giving one extra element to the first chunks
			size++
		}

		chunks[i] = nums[start : start+size] //this creates the chunk wirhout changing the original order
		start += size                        //moving to the starting index of the next chunk
	}
	return chunks
}

// MergeTwo merges two sorted slices into one new sorted slice.        (grade 6)
func MergeTwo(a, b []int) []int {
	// TODO
	result := make([]int, 0, len(a)+len(b))

	i := 0
	j := 0

	for i < len(a) && j < len(b) { //compare elements until one of the slices ends.
		if a[i] < b[j] {
			result = append(result, a[i])
			i++
		} else {
			result = append(result, b[j])
			j++
		}
	}
	// adds any remaining elements from both slices.
	result = append(result, a[i:]...)
	result = append(result, b[j:]...)

	return result
}

// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7)
func MergeAll(chunks [][]int) []int {
	// TODO
	//return an empty slice if there are no chunks
	if len(chunks) == 0 {
		return []int{}
	}
	//keep merging until only one chunk remains.
	for len(chunks) > 1 {
		merged := make([][]int, 0)

		//merge chunks in pairs
		for i := 0; i < len(chunks); i += 2 {
			if i+1 < len(chunks) {
				merged = append(merged, MergeTwo(chunks[i], chunks[i+1]))
			} else {
				//keeping the last chunk if it has no pair.
				merged = append(merged, chunks[i])
			}
		}
		//use the merged chunks for the next iteration
		chunks = merged
	}
	return MergeTwo(chunks[0], nil)
}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
func SortChunks(chunks [][]int, sortFn func([]int)) {
	// TODO
	//creates a waitgroup to track the goroutines
	var wg sync.WaitGroup

	for _, chunk := range chunks {
		//increase the number of goroutines to wait for
		wg.Add(1)

		//sorts each chunk in its own goroutine
		go func(c []int) {
			// marks the goroutine as finished when it returns
			defer wg.Done()
			sortFn(c)
		}(chunk)
	}

	wg.Wait() // wait until all goroutines have finished
}

// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll.
// nums itself must not change.                                        (grade 9)
func ConcurrentSort(nums []int) []int {
	// TODO
	numsCopy := make([]int, len(nums))
	copy(numsCopy, nums)

	k := ChunkCount(len(numsCopy))
	chunks := SplitChunks(numsCopy, k)

	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
func ParseNumbers(text string) ([]int, error) {
	// TODO
	//creates an empty slice and split the text into lines
	numbers := make([]int, 0)
	lines := strings.Split(text, "\n")

	for i, line := range lines {
		//remove whitespace from the beginning and end
		line = strings.TrimSpace(line)

		//skip empty lines
		if line == "" {
			continue
		}

		//convert the string into integer.
		number, err := strconv.Atoi(line)

		//returns an error with the line number if conversion fails
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q", i+1, line)
		}
		//adds the valid number to the slice
		numbers = append(numbers, number)
	}

	return numbers, nil
}
