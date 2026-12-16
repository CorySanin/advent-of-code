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
	fullLen := len(current)
	partM1 := current
	partM0 := current

	cutoff := 0
	for i := 1; true; i++ {
		triNum := (i * (i + 1)) / 2
		if triNum+len(current) > start+passLen {
			cutoff = i
			break
		}
	}

	for i := 1; fullLen < start+passLen; i++ {
		part := slices.Clone(current[0:i])
		fullLen += i
		slices.Reverse(part)
		if i <= cutoff {
			current = append(current[1:], part...)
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

func solvePuzzle2(input []string) string {
	ini := common.ReadIni(input, ":")
	seed := []rune(ini[SEED])
	passLen := common.ParseInt(ini[PASS_LEN])
	start := common.ParseInt(ini[PASS_START]) - 1
	end := start + passLen
	output := ""

	for index := start; index < end; index++ {
		x := index
		for {
			if x < len(seed) {
				break
			}

			tWidth := 0
			for i := 1; true; i++ {
				triNum := (i * (i + 1)) / 2
				if triNum+len(seed) > x {
					tWidth = i
					break
				}
			}
			tSize := ((tWidth * (tWidth + 1)) / 2) + len(seed)
			x = tSize - x + tWidth - 2
		}
		output = output + string(seed[x])
	}

	return output
}

func main() {
	lines := common.GetLines(strings.TrimSpace(common.ReadFile()))
	timer := common.StartTime()
	log.Printf("answer: %s", solvePuzzle2(lines))
	timer.AndTime()
}
