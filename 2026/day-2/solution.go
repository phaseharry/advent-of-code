package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}

	validColors := map[byte]struct{}{
		'r': {},
		'o': {},
		'y': {},
		'g': {},
		'b': {},
		'v': {},
	}

	cycle := "roygbv"
	landscape := cycle
	program := strings.TrimSpace(string(data))
	// tracks how many cycles of "roygbv" we've been in
	distance := 0

	for i := 0; i < len(program); i++ {
		color := program[i]
		_, ok := validColors[color]
		if !ok {
			panic(fmt.Sprintf("unexpected direction %c", color))
		}

		// extend landscape if we're out of space
		if distance+1 >= len(landscape) {
			landscape += cycle
		}

		for landscape[distance+1] != color {
			distance += 1
			if distance+1 >= len(landscape) {
				landscape += cycle
			}
		}
		// once we reach the target color, need to increment up to it
		distance += 1
	}

	fmt.Printf("traversed %d\n", distance)
}
