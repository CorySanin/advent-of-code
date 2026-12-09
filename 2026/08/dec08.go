package main

import (
	"log"
	"slices"
	"strings"

	"git.sanin.dev/corysanin/advent-of-code/common"
)

const (
	SEED       = "Seed"
	PASS_START = "Password start"
	PASS_LEN   = "Password length"
)

func solvePuzzle1(input []string) string {
	ini := common.ReadIni(input, ":")
	current := []rune(ini[SEED])
	start := common.ParseInt(ini[PASS_START])
	passLen := common.ParseInt(ini[PASS_LEN])
	for i := 1; len(current) < start+passLen; i++ {
		part := slices.Clone(current[(i - 1) : (2*i)-1])
		slices.Reverse(part)
		current = append(current, part...)
	}
	return string(current[start-1 : start+passLen-1])
}

func solvePuzzle2(input []string) string {
	ini := common.ReadIni(input, ":")
	current := []rune(ini[SEED])
	start := common.ParseInt(ini[PASS_START])
	passLen := common.ParseInt(ini[PASS_LEN])
	fullLen := len(current)
	partM1 := current
	partM0 := current

	cutoff := 0
	for i := 1; true; i++ {
		triNum := (i * (i + 1)) / 2
		if triNum > start+passLen {
			cutoff = i
			break
		}
	}

	log.Printf("cutoff: %d", cutoff)

	for i := 1; fullLen < start+passLen; i++ {
		part := slices.Clone(current[0:i])
		fullLen += i
		slices.Reverse(part)
		if i <= cutoff {
			current = append(current[1:], part...)
			log.Printf("current slice length: %d", len(current))
		}
		partM1 = partM0
		partM0 = part
	}
	fromEnd := fullLen - start
	haystack := string(partM0)
	if fromEnd+1 > len(haystack) {
		haystack = string(partM1) + haystack
	}
	calcIndex := len(haystack) - fromEnd
	return string(haystack[calcIndex-1 : calcIndex+passLen-1])
}

func main() {
	lines := common.GetLines(strings.TrimSpace(common.ReadFile()))
	timer := common.StartTime()
	// log.Printf("answer 1: %s", solvePuzzle1(lines))
	timer.AndTime()
	timer = common.StartTime()
	log.Printf("answer 2: %s", solvePuzzle2(lines))
	timer.AndTime()
}
