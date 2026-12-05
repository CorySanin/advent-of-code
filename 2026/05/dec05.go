package main

import (
	"fmt"
	"log"
	"strconv"
	"strings"

	"git.sanin.dev/corysanin/advent-of-code/common"
)

const (
	NOP   = iota
	NUM   = iota
	MULTI = iota
	DIV   = iota
	SWAP  = iota
	OCT   = iota
	BKSP  = iota
)

type FancyButtonsManager struct {
	buttons   []FancyButton
	firstable []FancyButton
	results   map[string]int
}

func intPow(a int, b int) int {
	result := 1
	for range b {
		result = result * a
	}
	return result
}

func seqToString(seq []FancyButton) string {
	var str strings.Builder
	for _, b := range seq {
		str.WriteString(b.name)
	}
	return str.String()
}

func resolveSequence(seq []FancyButton) int {
	res := 0
	for _, b := range seq {
		res = b.f(res)
	}
	return res
}

func (bm *FancyButtonsManager) calcResults(maxButts int) {
	buttonCount := len(bm.buttons)
	bm.results = make(map[string]int)
	for _, startOp := range bm.firstable {
		start := startOp.f(0)
		bm.results[startOp.name] = start

		for x := 0; x < intPow(buttonCount, maxButts-1); x++ {
			sequence := append(make([]FancyButton, 0), startOp)
			rem := x
			for i := 0; i < maxButts-1; i++ {
				op := bm.buttons[rem%buttonCount]
				sequence = append(sequence, op)
				key := seqToString(sequence)
				res := resolveSequence(sequence)
				bm.results[key] = res
				log.Printf("%s: %d", key, res)
				if res == 0 || res == start {
					break
				}
				rem = rem / buttonCount
			}
		}
	}
}

func (bm *FancyButtonsManager) sumResults(print bool) int {
	unique := make(map[int]string)
	for seq, num := range bm.results {
		unique[num] = seq
	}
	if print {
		log.Print("---------------------")
	}
	total := 0
	for num, seq := range unique {
		if print {
			log.Printf("%d: %s", num, seq)
		}
		total += num
	}
	return total
}

type FancyButton struct {
	name      string
	op        int
	f         func(int) int
	firstable bool
}

func identifyOp(button string) FancyButton {
	runes := []rune(button)
	op := NOP
	f := func(curr int) int {
		return curr
	}
	firstable := false

	if runes[1] == rune('*') {
		op = MULTI
		i := common.ParseInt(string(runes[2 : len(runes)-1]))
		f = func(curr int) int {
			return curr * i
		}
	} else if runes[1] == rune('/') {
		op = DIV
		i := common.ParseInt(string(runes[2 : len(runes)-1]))
		f = func(curr int) int {
			return curr / i
		}
	} else if runes[1] == rune('b') {
		op = BKSP
		f = func(curr int) int {
			str := strconv.Itoa(curr)
			str = str[0 : len(str)-1]
			if len(str) == 0 {
				return 0
			}
			return common.ParseInt(str)
		}
	} else if strings.Contains(button, "->") {
		op = SWAP
		operands := strings.Split(string(runes[1:len(runes)-1]), "->")
		firstable = operands[0] == "0"
		f = func(curr int) int {
			str := strconv.Itoa(curr)
			str = strings.ReplaceAll(str, operands[0], operands[1])
			return common.ParseInt(str)
		}
	} else if runes[1] == rune('o') {
		op = OCT
		f = func(curr int) int {
			oct_value := fmt.Sprintf("%o", curr)
			return common.ParseInt(oct_value)
		}
	} else {
		op = NUM
		val := string(runes[1 : len(runes)-1])
		firstable = true
		f = func(curr int) int {
			str := strconv.Itoa(curr)
			return common.ParseInt(str + val)
		}
	}

	return FancyButton{
		name:      button,
		op:        op,
		f:         f,
		firstable: firstable,
	}
}

func makeFancyButtonsManager(buttons []string) FancyButtonsManager {
	fancyButtons := make([]FancyButton, 0)
	firstable := make([]FancyButton, 0)

	for _, str := range buttons {
		button := identifyOp(str)
		fancyButtons = append(fancyButtons, button)
		if button.firstable {
			firstable = append(firstable, button)
		}
	}

	return FancyButtonsManager{
		buttons:   fancyButtons,
		firstable: firstable,
	}
}

func solvePuzzle1(input []string) int {
	bm := makeFancyButtonsManager(input)
	bm.calcResults(3)
	return bm.sumResults(true)
}

// func solvePuzzle2(lines []string) int {
// }

func main() {
	lines := common.GetLines(common.ReadFile())
	log.Printf("answer 1: %d", solvePuzzle1(common.GetTokens(lines[0])))
	// log.Printf("answer 2: %d", solvePuzzle2(lines))
}
