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

	colorCount := map[byte]int{
		'r': 0,
		'o': 0,
		'y': 0,
		'g': 0,
		'b': 0,
		'v': 0,
	}
	program := strings.TrimSpace(string(data))

	// get the count of all the characters so we can know what's available
	for i := 0; i < len(program); i++ {
		color := program[i]
		if _, ok := colorCount[color]; !ok {
			panic(fmt.Sprintf("unexpected direction %c", color))
		}
		colorCount[color]++
	}

	cycle := "roygbv"
	// from the start "r" is always the best option to pick since we start on "r" as part of the cycle so
	//
	// cycle 1			cycle 2
	// 0 1 2 3 4 5  0 1 2 3 4 5
	// r o y g b v  r o y g b v
	//
	// we get a 6 jump every time
	// tracks how many cycles of "roygbv" we've been in
	distance := 0
	previousChar := cycle[0]
	highestRankChar := byte('r')
	for colorCount[highestRankChar] > 0 {
		currentCharOffset := strings.IndexByte(cycle, highestRankChar)
		previousCharOffset := strings.IndexByte(cycle, previousChar)
		// need to add 6 because go modules can result in a negative number if the result is number getting modulo'ed is negative.
		// this happens when we're going from high offset to a low offset character within the next cycle (cycle1)"roygbc" -> (cycle2)"roygbc"
		// eg. v -> o (offset 5 -> 1)
		// (1 - 5) % 6 == -4
		//
		// adding 6 to the operation before the modulus would give us the actual distance
		// (1 - 5 + 6) % 6 == 2
		// p = previous, c = current where p jumps to c
		//
		// 					 p    c
		// 0 1 2 3 4 5  0 1 2 3 4 5
		// r o y g b v  r o y g b v
		//
		// in this case, it traversed v -> r -> o which is a distance of 0
		//
		// formula: (to - from + 6) % 6
		distanceBetween := (currentCharOffset - previousCharOffset + 6) % 6

		// special case for full cycle traversal
		// p            c
		// 0 1 2 3 4 5  0 1 2 3 4 5
		// r o y g b v  r o y g b v
		//
		// (0 - 0 + 6) % 6 == 0
		// if the mod produced 0, we know it was the same character and traversed the whole cycle making it a distance of 6
		if distanceBetween == 0 {
			distanceBetween = 6
		}
		distance += distanceBetween

		previousChar = highestRankChar
		colorCount[highestRankChar]--

		// picking the next character with the highest ranking (most spaces jumped from the current character)
		// ranking is as follows if the character is available
		// 1. same character - full cycle jump of 6
		// 2. one character before current character in the next cycle (ex. if current character is v, then b). will lead to a jump of 5
		// 3. two characters before current character in the next cycle (ex. if current character is v, then g). wil lead to a jump of 4
		// etc...
		if count, _ := colorCount[highestRankChar]; count >= 1 {
			continue
		}

		// iterate through all characters except for the current character starting with the character right before current character in the cycle
		// and find one with any counts higher than zero and use it.
		// r o y g b v
		//
		// current character: "y"
		// and it has been fully utilized to traverse the distance. check to see if there's avaiable moves in the following order
		// o -> r -> v -> b -> g
		for i := range 5 {
			nextHighestRankOffset := (currentCharOffset - i + 6) % 6
			nextHighestChar := cycle[nextHighestRankOffset]
			if count, _ := colorCount[nextHighestChar]; count > 0 {
				highestRankChar = nextHighestChar
				break
			}
		}
	}

	fmt.Printf("traversed %d\n", distance)
}
