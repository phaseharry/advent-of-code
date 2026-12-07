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
	// creates a 2D grid where each row is a line in the input.txt file and each byte is an element within the array
	grid := bytes.Split(bytes.TrimSpace(data), []byte("\n"))

	isTree := func(row, col int) bool {
		return row >= 0 && row < len(grid) && col >= 0 && col < len(grid[row]) && grid[row][col] == '#'
	}

	squares := 0
	for row := range len(grid) {
		for col := range len(grid[row]) {
			if !isTree(row, col) {
				continue
			}
			// try every cell that's right & down of the first '#'. going right & down ensures we don't try to make duplicate squares that we've already been created in an earlier row & col.

			// the first row and col will serve as an anchor to find the 3 other trees that makes a square. (corner one = row, col)
			for deltaRow := 0; row+deltaRow < len(grid); deltaRow++ {
				for deltaCol := 1; col+deltaCol < len(grid[row]); deltaCol++ {
					turnedRow, turnedCol := deltaCol, -deltaRow
					// cornerTwo = (row + deltaRow, c + deltaCol)
					// cornerThree = cornerTwo (row + deltaRow, c + deltaCol) + (turnedRow, turnedCol)
					// cornerFour = (row + turnedRow, col + turnedCol)
					if isTree(row+deltaRow, col+deltaCol) && isTree(row+deltaRow+turnedRow, col+deltaCol+turnedCol) && isTree(row+turnedRow, col+turnedCol) {
						squares++
					}
				}
			}
		}
	}

	fmt.Printf("There are %d squares\n", squares)
}
