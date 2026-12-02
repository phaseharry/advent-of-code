package main

import (
	"bufio"
	"container/heap"
	"fmt"
	"os"
	"strconv"
)

type NumberCountEntry struct {
	number int
	count  int
}

func main() {
	f, err := os.Open("input.txt")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	numCounts := make(map[int]int)

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text() // removes trailing "\n"
		num, err := strconv.Atoi(line)
		if err != nil {
			panic(err)
		}
		numCounts[num] += 1
	}

	// fmt.Printf("%v", numCounts)
	entries := make([]NumberCountEntry, 0, len(numCounts))
	for number, count := range numCounts {
		entries = append(entries, NumberCountEntry{number, count})
	}

	h := &MinHeap{}
	for _, entry := range entries {
		// if there is less than 3 entries in the heap, just append the current entry.
		// we only want the 3 numbers with the highest count
		if h.Len() < 3 {
			heap.Push(h, entry)
			continue
		}
		// remove the smallest top 3 count entry if the current entry has a higher count
		minEntry := (h.Peek()).(NumberCountEntry)
		if entry.count > minEntry.count {
			_ = heap.Pop(h)
			heap.Push(h, entry)
		}
	}
	fmt.Printf("%v\n", h)
	res := 1
	for h.Len() > 0 {
		entry := (heap.Pop(h)).(NumberCountEntry)
		res *= entry.number
	}

	fmt.Printf("solution: %d\n", res)
}

type MinHeap []NumberCountEntry

func (h MinHeap) Len() int { return len(h) }

func (h MinHeap) Less(i, j int) bool { return h[i].count < h[j].count }

func (h MinHeap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }

func (h *MinHeap) Push(x any) { *h = append(*h, x.(NumberCountEntry)) }

func (h *MinHeap) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[:n-1]
	return x
}

func (h MinHeap) Peek() any {
	if h.Len() > 0 {
		return h[0]
	}
	return nil
}
