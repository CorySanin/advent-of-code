package main

import (
	"log"
	"strings"

	"git.sanin.dev/corysanin/advent-of-code/common"
)

const (
	OBSTRCT_R = rune('#')
	DAMAGED_R = rune('.')
	VRTICAL_R = rune('|')
	HRIZNTL_R = rune('-')
	TOPLEFT_R = rune('J')
	TOPRITE_R = rune('L')
	BOTLEFT_R = rune('7')
	BOTRITE_R = rune('F')
)

type Tile struct {
	occupied bool
	top      bool
	right    bool
	bottom   bool
	left     bool
}

var OBSRUCTION = new(Tile{
	occupied: true,
})

func makeTile(ch rune) *Tile {
	switch ch {
	case DAMAGED_R:
		return new(Tile{})
	case VRTICAL_R:
		return new(Tile{
			occupied: true,
			top:      true,
			bottom:   true,
		})
	case HRIZNTL_R:
		return new(Tile{
			occupied: true,
			left:     true,
			right:    true,
		})
	case TOPLEFT_R:
		return new(Tile{
			occupied: true,
			top:      true,
			left:     true,
		})
	case TOPRITE_R:
		return new(Tile{
			occupied: true,
			top:      true,
			right:    true,
		})
	case BOTLEFT_R:
		return new(Tile{
			occupied: true,
			bottom:   true,
			left:     true,
		})
	case BOTRITE_R:
		return new(Tile{
			occupied: true,
			bottom:   true,
			right:    true,
		})
	default:
		return OBSRUCTION
	}
}

func (t *Tile) toRune() rune {
	if !t.occupied {
		return DAMAGED_R
	} else if t.top && t.bottom {
		return VRTICAL_R
	} else if t.left && t.right {
		return HRIZNTL_R
	} else if t.right && t.bottom {
		return BOTRITE_R
	} else if t.left && t.bottom {
		return BOTLEFT_R
	} else if t.top && t.right {
		return TOPRITE_R
	} else if t.top && t.left {
		return TOPLEFT_R
	}
	return OBSTRCT_R
}

func (t *Tile) reset() {
	t.left = false
	t.right = false
	t.top = false
	t.bottom = false
}

func (t *Tile) basePrintTime() int {
	if t.top && t.bottom {
		return 2
	} else if t.left && t.right {
		return 3
	} else if t.right && t.bottom {
		return 5
	} else if t.left && t.bottom {
		return 7
	} else if t.top && t.right {
		return 11
	} else if t.top && t.left {
		return 13
	}
	return 0
}

type PCB struct {
	board  []*Tile
	width  int
	height int
}

func makePCB(input []string) *PCB {
	pcb := new(PCB{
		width:  len(input[0]),
		height: len(input),
	})
	board := make([]*Tile, pcb.height*pcb.width)
	for i, ch := range strings.Join(input, "") {
		board[i] = makeTile(ch)
	}
	pcb.board = board
	return pcb
}

func (pcb *PCB) fillGrid() {
	insertions := 1
	for insertions > 0 {
		insertions = 0
		for x := range pcb.width {
			for y := range pcb.height {
				tile := pcb.getElement(x, y)
				if tile.occupied {
					continue
				}
				potentials := 0
				left := pcb.getElement(x-1, y)
				right := pcb.getElement(x+1, y)
				top := pcb.getElement(x, y-1)
				bottom := pcb.getElement(x, y+1)
				if left.right {
					tile.left = true
					potentials++
				}
				if right.left {
					tile.right = true
					potentials++
				}
				if top.bottom {
					tile.top = true
					potentials++
				}
				if bottom.top {
					tile.bottom = true
					potentials++
				}
				if potentials > 2 {
					tile.reset()
					continue
				} else if potentials == 2 {
					tile.occupied = true
					insertions++
					continue
				}
				if !left.occupied {
					potentials++
					tile.left = true
				}
				if !right.occupied {
					potentials++
					tile.right = true
				}
				if !top.occupied {
					potentials++
					tile.top = true
				}
				if !bottom.occupied {
					potentials++
					tile.bottom = true
				}
				if potentials == 2 {
					tile.occupied = true
					insertions++
				} else {
					tile.reset()
				}
			}
		}
	}
}

func (pcb *PCB) GetPrintTime() int {
	totalTime := 0
	for x := range pcb.width {
		for y := range pcb.height {
			t := pcb.getElement(x, y)
			totalTime += t.basePrintTime() * (1 + y + (1000 * x))
		}
	}
	return totalTime
}

func (pcb *PCB) getElement(col int, row int) *Tile {
	if col < 0 || row < 0 || row >= pcb.height || col >= pcb.width {
		return OBSRUCTION
	}
	return pcb.board[row*pcb.width+col]
}

func (pcb *PCB) toString() string {
	str := []rune{rune('\n')}
	for y := range pcb.height {
		for x := range pcb.width {
			str = append(str, pcb.getElement(x, y).toRune())
			if x == pcb.width-1 {
				str = append(str, rune('\n'))
			}
		}
	}
	return string(str)
}

func (pcb *PCB) showGrid() {
	log.Print(pcb.toString())
}

func solvePuzzle1(input []string) int {
	pcb := makePCB(input)
	pcb.fillGrid()
	pcb.showGrid()
	return pcb.GetPrintTime()
}

func solvePuzzle2(input []string) int {
	return len(input)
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
