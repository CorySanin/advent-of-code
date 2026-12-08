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
	return ""
}

func main() {
	lines := common.GetLines(strings.TrimSpace(common.ReadFile()))
	timer := common.StartTime()
	log.Printf("answer 1: %s", solvePuzzle1(lines))
	timer.AndTime()
	timer = common.StartTime()
	log.Printf("answer 2: %s", solvePuzzle2(lines))
	timer.AndTime()
}
