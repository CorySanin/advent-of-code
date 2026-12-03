package main

import (
	"log"
	"slices"
	"strconv"
	"strings"

	"git.sanin.dev/corysanin/advent-of-code/common"
)

type idInfo struct {
	id        int
	frequency int
}

func toFrequencyObjects(lines []string) []idInfo {
	dictionary := make(map[int]int)
	for _, line := range lines {
		str := strings.TrimSpace(line)
		if str == "" {
			continue
		}
		i, err := strconv.Atoi(str)
		common.Check(err)
		if _, exists := dictionary[i]; !exists {
			dictionary[i] = 0
		}
		dictionary[i]++
	}
	var idInfos []idInfo = make([]idInfo, 0)
	for id, freq := range dictionary {
		idInfos = append(idInfos, idInfo{id: id, frequency: freq})
	}
	return idInfos
}

func solvePuzzle1(lines []string) int {
	idInfos := toFrequencyObjects(lines)
	slices.SortFunc(idInfos, func(a idInfo, b idInfo) int {
		return b.frequency - a.frequency
	})
	return idInfos[0].id * idInfos[1].id * idInfos[2].id
}

func solvePuzzle2(lines []string) int {
	idInfos := toFrequencyObjects(lines)
	slices.SortFunc(idInfos, func(a idInfo, b idInfo) int {
		return a.frequency - b.frequency
	})
	return idInfos[0].id * idInfos[1].id * idInfos[2].id
}

func main() {
	lines := common.GetLines(common.ReadFile())
	log.Printf("answer 1: %d", solvePuzzle1(lines))
	log.Printf("answer 2: %d", solvePuzzle2(lines))
}
