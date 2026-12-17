package main

import (
	"log"
	"math"
	"slices"
	"strings"

	"git.sanin.dev/corysanin/advent-of-code/common"
)

const (
	CHUNK = 100000
)

type answerrange struct {
	low  int
	high int
}

func makeAnswerRange(init int) *answerrange {
	return new(answerrange{
		low:  init,
		high: init,
	})
}

func (ans *answerrange) update(results []int) {
	min := results[0]
	max := results[0]
	for _, n := range results {
		if n < min {
			min = n
		}
		if n > max {
			max = n
		}
	}
	ans.high = max
	ans.low = min
}

type instruction struct {
	neg     bool
	operand int
	gt      bool
	lt      bool
	comp    int
}

func (i *instruction) doOp(acc int) int {
	if i.gt && acc <= i.comp {
		return acc
	} else if i.lt && acc >= i.comp {
		return acc
	}
	operand := acc
	if i.neg {
		operand = 0 - operand
	}
	return operand + i.operand
}

func (i *instruction) doAlgebra(result int) []int {
	possible := result - i.operand
	if i.neg {
		possible = i.operand - result
	}
	if (!i.gt && !i.lt) || possible == result {
		return []int{possible}
	}
	values := make([]int, 0)
	if (i.gt && possible > i.comp) || (i.lt && possible < i.comp) {
		values = append(values, possible)
	}
	if (i.gt && result <= i.comp) || (i.lt && result >= i.comp) {
		values = append(values, result)
	}
	return values
}

func makeInstruction(line string) *instruction {
	rhs := strings.TrimSpace(line[6:])
	parts := strings.Split(rhs, " if ")
	components := strings.Split(parts[0], " ")
	neg := components[1] == "-"
	operand := components[2]
	if neg {
		operand = components[0]
	}
	comp := 0
	gt := false
	lt := false
	if len(parts) > 1 {
		parts = strings.Split(parts[1], " ")
		gt = strings.Contains(parts[1], ">")
		lt = strings.Contains(parts[1], "<")
		comp = common.ParseInt(parts[2])
	}

	return new(instruction{
		neg:     neg,
		operand: common.ParseInt(operand),
		gt:      gt,
		lt:      lt,
		comp:    comp,
	})
}

func makeInstructions(lines []string) []*instruction {
	instructions := make([]*instruction, 0)
	for _, line := range lines {
		instructions = append(instructions, makeInstruction(line))
	}
	return instructions
}

func solvePuzzle1(lines []string, initial int) int {
	ops := makeInstructions(lines)
	acc := initial
	for _, op := range ops {
		acc = op.doOp(acc)
	}
	return acc
}

func doesMatch(ops []*instruction, initial int, match int, c chan int) {
	acc := initial
	for _, op := range ops {
		acc = op.doOp(acc)
	}
	if acc == match {
		c <- 1
	} else {
		c <- 0
	}
}

func doChunk(ops []*instruction, start int, match int) (int, int) {
	matches := 0
	c := make(chan int)
	i := start
	if i == math.MaxInt {
		doesMatch(ops, i, match, c)
		return <-c, start
	}
	for i = start; i < math.MaxInt && i < start+CHUNK; i++ {
		go doesMatch(ops, i, match, c)
	}
	for range CHUNK {
		matches += <-c
	}
	return matches, i
}

func solvePuzzle2(lines []string, match int) int {
	ops := makeInstructions(lines)
	slices.Reverse(ops)
	ansRange := makeAnswerRange(match)
	for i, op := range ops {
		log.Printf("processing instruction %d", i)
		answers := op.doAlgebra(ansRange.high)
		answers = append(answers, op.doAlgebra(ansRange.low)...)
		ansRange.update(answers)
	}
	slices.Reverse(ops)
	space := ansRange.high - ansRange.low
	log.Printf("checking values from %d to %d (%d possibilities...)", ansRange.low, ansRange.high, space)
	i := ansRange.low
	matches := 0
	lastPercent := 0
	for i <= ansRange.high {
		m, n := doChunk(ops, i, match)
		matches += m
		i = n
		if percent := int(math.Floor(100 * float64(i-ansRange.low) / float64(space))); percent != lastPercent {
			log.Printf("%d matches, %d%% complete", matches, percent)
		}
	}
	return matches
}

func main() {
	lines := common.GetLines(strings.TrimSpace(common.ReadFile()))
	timer := common.StartTime()
	log.Printf("answer 1: %d", solvePuzzle1(lines, 2026))
	timer.AndTime()
	timer = common.StartTime()
	log.Printf("answer 2: %d", solvePuzzle2(lines, 2026))
	timer.AndTime()
}
