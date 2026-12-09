// Mathis Guillin-Goutte 260ADB198
// Resources used: Chat gpt, link: https://chatgpt.com/share/6b19bbc9-0c80-83eb-8b2b-2e8895ab9a44
package main

import (
	"fmt"
	"strconv"
	"strings"
)

// Chat gpt prompt:"guide me for this project" and then I askek when I needed more information or when I was blocked. And I also used it to verified the whole project

// Fill in your details: plain ASCII, no spaces (for example "Anna", "Berzina", "221RDB123").
const (
	StudentName    = "Mathis"
	StudentSurname = "Guillin-Goutte"
	StudentID      = "260ADB198"
)

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is your own code.

// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.                              (grade 4)
// I did this part by myself with some help and gpt confirmed to me that it was correct

func ChunkCount(n int) int {
	k := 1
	for k*k < n { // smallest k with k*k >= n, which is ceil(sqrt(n))
		k++
	}
	if k < 4 {
		return 4
	}
	return k
}

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  (grade 5)
func SplitChunks(nums []int, k int) [][]int {
	size := len(nums) / k  // every chunk has at least this many numbers
	extra := len(nums) % k // the first "extra" chunks get one more
	chunks := make([][]int, k)
	start := 0
	for i := 0; i < k; i++ {
		end := start + size
		if i < extra {
			end++
		}
		chunks[i] = nums[start:end]
		start = end
	}
	return chunks
}

// chat gpt help a lot on this one, prompt "help me with MergeTwo"
// MergeTwo merges two sorted slices into one new sorted slice.        (grade 6)
func MergeTwo(a, b []int) []int {
	result := make([]int, 0, len(a)+len(b))
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			result = append(result, a[i])
			i++
		} else {
			result = append(result, b[j])
			j++
		}
	}
	// one of the two slices is finished: add what is left of the other one
	result = append(result, a[i:]...)
	result = append(result, b[j:]...)
	return result
}

// for the next two I did them  by myself with some help and gpt confirmed to me that it was correct
// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7)
func MergeAll(chunks [][]int) []int {
	// merge the chunks two by two, again and again, until only one is left
	for len(chunks) > 1 {
		var next [][]int
		for i := 0; i+1 < len(chunks); i += 2 {
			next = append(next, MergeTwo(chunks[i], chunks[i+1]))
		}
		if len(chunks)%2 == 1 { // odd one out goes to the next round
			next = append(next, chunks[len(chunks)-1])
		}
		chunks = next
	}
	if len(chunks) == 0 {
		return []int{}
	}
	return MergeTwo(chunks[0], nil) // a new slice, not the chunk itself
}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
func SortChunks(chunks [][]int, sortFn func([]int)) {
	done := make(chan bool)
	for _, c := range chunks {
		go func(chunk []int) {
			sortFn(chunk)
			done <- true // tell that this goroutine is finished
		}(c)
	}
	// wait for one "done" per chunk
	for i := 0; i < len(chunks); i++ {
		<-done
	}
}

// I did this part by myself with some help and gpt confirmed to me that it was correct

// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll.
// nums itself must not change.                                        (grade 9)
func ConcurrentSort(nums []int) []int {
	copied := append([]int{}, nums...) // chunks share memory with their slice: sort a copy
	k := ChunkCount(len(copied))
	chunks := SplitChunks(copied, k)
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// I did this partially by myself and gpt corrected me and confirmed to me that it was correct

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
func ParseNumbers(text string) ([]int, error) {
	var nums []int
	for i, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line) // removes spaces, tabs and \r
		if line == "" {
			continue
		}
		n, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q", i+1, line)
		}
		nums = append(nums, n)
	}
	return nums, nil
}
