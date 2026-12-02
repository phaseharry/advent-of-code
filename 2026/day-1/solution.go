package main

import (
	"bufio"
	"cmp"
	"fmt"
	"os"
	"slices"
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

	entries := make([]NumberCountEntry, 0, len(numCounts))
	for number, count := range numCounts {
		entries = append(entries, NumberCountEntry{number, count})
	}

	slices.SortFunc(entries, func(a, b NumberCountEntry) int {
		return cmp.Compare(a.count, b.count)
	})

	threeHighestCountResult, threeLowestCountResult := 1, 1

	for i := range 3 {
		threeHighestCountResult *= entries[len(entries)-1-i].number
		threeLowestCountResult *= entries[i].number
	}
	fmt.Printf("first solution: %d\n, second solution: %d\n", threeHighestCountResult, threeLowestCountResult)
}
