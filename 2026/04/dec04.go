package main

import (
	"log"
	"strings"

	"git.sanin.dev/corysanin/advent-of-code/common"
)

const MISSING rune = rune('?')

func getCharspace(line string) []rune {
	runes := make([]rune, 0)
	encounteredRunes := make(map[rune]bool)
	for _, r := range line {
		if r != MISSING {
			encounteredRunes[r] = true
		}
	}
	for r := range encounteredRunes {
		runes = append(runes, r)
	}
	return runes
}

func findAPattern(charspace []rune, line string, working string) *string {
	lineAsRunes := []rune(line)
	pattern := ""
	for i, r := range working {
		compRune := r
		for x := i; x < len(lineAsRunes); x += len(working) {
			if compRune == MISSING {
				compRune = lineAsRunes[x]
				continue
			}
			if compRune != lineAsRunes[x] && lineAsRunes[x] != MISSING {
				return nil
			}
		}
		if compRune == MISSING {
			compRune = charspace[0]
		}
		pattern = pattern + string(compRune)
	}
	return &pattern
}

func shortestSequence(line string) string {
	charspace := getCharspace(line)
	for target := len(charspace); target < len(line); target++ {
		whatWeAreDealingWith := line[0:target]
		if pat := findAPattern(charspace, line, whatWeAreDealingWith); pat != nil {
			return *pat
		}
	}
	return line
}

func getEfficientSequenceLength(line string) int {
	trimmed := strings.TrimFunc(line, func(r rune) bool {
		return r == MISSING
	})
	if result := len(shortestSequence(trimmed)); result > 0 {
		return result
	}
	return 1
}

func solvePuzzle1(lines []string) int {
	total := 0
	for _, line := range lines {
		total += getEfficientSequenceLength(line)
	}
	return total
}

func solvePuzzle2(lines []string) int {
	return getEfficientSequenceLength(strings.Join(lines, ""))
}

func main() {
	lines := common.GetLines(common.ReadFile())
	timer := common.StartTime()
	log.Printf("answer 1: %d", solvePuzzle1(lines))
	timer.AndTime()
	timer = common.StartTime()
	log.Printf("answer 2: %d", solvePuzzle2(lines))
	timer.AndTime()
}
