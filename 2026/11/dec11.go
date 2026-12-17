package main

import (
	"log"
	"strings"

	"git.sanin.dev/corysanin/advent-of-code/common"
)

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

func solvePuzzle2(lines []string, acc int) int {
	return 0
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
