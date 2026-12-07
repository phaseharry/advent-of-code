package main

import (
	"bytes"
	"fmt"
	"os"
)

func main() {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	fmt.Println(string(data))
	// creates a 2D grid where each row is a line in the input.txt file and each byte is an element within the array
	grid := bytes.Split(bytes.TrimSpace(data), []byte("\n"))

	squares := 0
	for r := range len(grid) {
		for c := range len(grid[r]) {
			// if the current grid is not a '#' then it cannot be the start of our square ("top left")
			if grid[r][c] != '#' {
				continue
			}

			down := r + 1
			right := c + 1

			for down < len(grid) && right < len(grid[r]) {
				// if the top left, bottom left, and top right are '#', check if the bottom right cell is also a '#'
				if grid[down][c] == '#' && grid[r][right] == '#' && grid[down][right] == '#' {
					squares += 1
				}
				down += 1
				right += 1
			}
		}
	}

	fmt.Printf("There are %d squares\n", squares)
}
