// Ismet Orbay Gursoy 241ADB156
// Resources used: A Tour of Go (https://go.dev/tour), assignment text on Moodle (sync.WaitGroup example), AI (ChatGPT) - Links: https://chatgpt.com/share/6b173866-8f34-83eb-8f17-e3d8419ce1c3

package main

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
)

// Fill in your details: plain ASCII, no spaces (for example "Anna", "Berzina", "221RDB123").
const (
	StudentName    = "Ismet"
	StudentSurname = "Gursoy"
	StudentID      = "241ADB156"
)

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is your own code.

// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.                              (grade 4)
func ChunkCount(n int) int {
	// AI (ChatGPT): prompt
	//   "What is the purpose of ChunkCount in Go? What does ceil(sqrt(n)) mean and why is
	//   the k*k >= n check used? Can you explain the logic?" Link: https://chatgpt.com/share/6b173866-8f34-83eb-8f17-e3d8419ce1c3
	//   It explained the ceil(sqrt(n)) calculation; I wrote it as a loop with integers.
	k := 0
	for k*k < n {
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
	// AI (ChatGPT): prompt
	//   "How do we split a list into k equal chunks in Go? How do we distribute the remaining
	//   elements and why is copy used so the original list is not changed?" Link: https://chatgpt.com/share/6b173866-8f34-83eb-8f17-e3d8419ce1c3
	//   I used the explanation to understand how chunks are distributed and copied.
	chunks := make([][]int, k)
	size := len(nums) / k
	extra := len(nums) % k
	pos := 0
	for i := 0; i < k; i++ {
		n := size
		if i < extra {
			n++
		}
		chunk := make([]int, n)
		copy(chunk, nums[pos:pos+n])
		chunks[i] = chunk
		pos += n
	}
	return chunks
}

// MergeTwo merges two sorted slices into one new sorted slice.        (grade 6)
func MergeTwo(a, b []int) []int {
	// AI (ChatGPT): prompt
	//   "How do we merge two sorted lists into one sorted list in Go? What is the logic of
	//   using two indexes?" Link: https://chatgpt.com/share/6b173866-8f34-83eb-8f17-e3d8419ce1c3
	//   I used this explanation to understand how the merging process works.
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
	// one of them is finished, add the rest of the other one
	result = append(result, a[i:]...)
	result = append(result, b[j:]...)
	return result
}

// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7)
func MergeAll(chunks [][]int) []int {
	// AI (ChatGPT): no separate prompt for MergeAll; I used the merging idea from the MergeTwo
	//   prompt above (same conversation, Link: https://chatgpt.com/share/6b173866-8f34-83eb-8f17-e3d8419ce1c3).
	//   Merging the chunks pairwise round by round with MergeTwo is my own code.
	if len(chunks) == 0 {
		return nil
	}
	for len(chunks) > 1 {
		var next [][]int
		for i := 0; i < len(chunks); i += 2 {
			if i+1 < len(chunks) {
				next = append(next, MergeTwo(chunks[i], chunks[i+1]))
			} else {
				next = append(next, chunks[i]) // odd one out waits for the next round
			}
		}
		chunks = next
	}
	return chunks[0]
}

// SortChunks calls sortFn for every chunk, each in its own goroutine,
// and returns only after all of them are done.                        (grade 8)
func SortChunks(chunks [][]int, sortFn func([]int)) {
	// AI (ChatGPT): prompt
	//   "How can multiple goroutines run concurrently in Go and how can we wait for all of
	//   them to finish?" Link: https://chatgpt.com/share/6b173866-8f34-83eb-8f17-e3d8419ce1c3
	// I used this explanation to understand WaitGroup and goroutine synchronization.
	var wg sync.WaitGroup
	for _, c := range chunks {
		wg.Add(1)
		go func(chunk []int) {
			defer wg.Done()
			sortFn(chunk)
		}(c)
	}
	wg.Wait()
}

// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll.
// nums itself must not change.                                        (grade 9)
func ConcurrentSort(nums []int) []int {
	// SplitChunks copies the numbers, so sorting the chunks does not change nums.
	k := ChunkCount(len(nums))
	chunks := SplitChunks(nums, k)
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
func ParseNumbers(text string) ([]int, error) {
	// AI (ChatGPT): prompt
	//   "How do we read numbers from a text line by line in Go, skip blank lines and show
	//   the line number of an invalid number?" Link: https://chatgpt.com/share/6b173866-8f34-83eb-8f17-e3d8419ce1c3
	//   It used bufio.Scanner on a file; I used strings.Split on the text as the assignment says.
	// I used this explanation to understand line parsing and error handling.
	var nums []int
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		line = strings.TrimSpace(line) // also removes \r and tabs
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
