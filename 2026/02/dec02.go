package main

import (
	"log"

	"git.sanin.dev/corysanin/advent-of-code/common"
)

const waypoints string = "roygbv"

func solvePuzzle1(input string) int {
	runes := []rune(waypoints)
	currentPos := 0
	for _, v := range input {
		currentPos++
		for v != runes[currentPos%len(runes)] {
			currentPos++
		}
	}
	return currentPos
}

func solvePuzzle2(input string) string {
	r := rune('r')
	o := rune('o')
	y := rune('y')
	g := rune('g')
	b := rune('b')
	v := rune('v')
	freqeuncies := map[rune]int{r: 0, o: 0, y: 0, g: 0, b: 0, v: 0}
	for _, v := range input {
		freqeuncies[v]++
	}
	str := make([]rune, 0)
	for _, rune := range []rune{r, v, b, g, y, o} {
		for range freqeuncies[rune] {
			str = append(str, rune)
		}
	}
	return string(str)
}

func main() {
	input := common.ReadFile()
	log.Printf("answer 1: %d", solvePuzzle1(input))
	log.Printf("answer 2: %d", solvePuzzle1(solvePuzzle2(input)))
}
