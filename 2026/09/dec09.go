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
	occupied int
	top      bool
	right    bool
	bottom   bool
	left     bool
	x        int
	y        int
}

var OBSRUCTION = new(Tile{
	occupied: 2,
})

func makeTile(ch rune) *Tile {
	switch ch {
	case DAMAGED_R:
		return new(Tile{})
	case VRTICAL_R:
		return new(Tile{
			occupied: 2,
			top:      true,
			bottom:   true,
		})
	case HRIZNTL_R:
		return new(Tile{
			occupied: 2,
			left:     true,
			right:    true,
		})
	case TOPLEFT_R:
		return new(Tile{
			occupied: 2,
			top:      true,
			left:     true,
		})
	case TOPRITE_R:
		return new(Tile{
			occupied: 2,
			top:      true,
			right:    true,
		})
	case BOTLEFT_R:
		return new(Tile{
			occupied: 2,
			bottom:   true,
			left:     true,
		})
	case BOTRITE_R:
		return new(Tile{
			occupied: 2,
			bottom:   true,
			right:    true,
		})
	default:
		return OBSRUCTION
	}
}

func (t *Tile) toRune() rune {
	if t.occupied == 0 {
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
	} else if t.occupied == 2 {
		return OBSTRCT_R
	}
	return rune('@')
}

func (t *Tile) reset() {
	t.left = false
	t.right = false
	t.top = false
	t.bottom = false
}

func (t *Tile) connections() int {
	con := 0
	if t.left {
		con++
	}
	if t.right {
		con++
	}
	if t.top {
		con++
	}
	if t.bottom {
		con++
	}
	return con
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
	board    []*Tile
	width    int
	height   int
	expected int
}

func makePCB(input []string) *PCB {
	pcb := new(PCB{
		width:    len(input[0]),
		height:   len(input),
		expected: 0,
	})
	board := make([]*Tile, pcb.height*pcb.width)
	for i, ch := range strings.Join(input, "") {
		board[i] = makeTile(ch)
		if ch != OBSTRCT_R {
			pcb.expected++
		}
	}
	pcb.board = board
	for x := range pcb.width {
		for y := range pcb.height {
			t := pcb.getElement(x, y)
			t.x = x
			t.y = y
		}
	}
	return pcb
}

func (pcb *PCB) fillGrid() {
	insertions := 1
	for insertions > 0 {
		insertions = 0
		for x := range pcb.width {
			for y := range pcb.height {
				tile := pcb.getElement(x, y)
				if tile.occupied == 2 {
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
					tile.occupied = potentials
					insertions++
					continue
				}
				if left.occupied == 0 {
					potentials++
					tile.left = true
				}
				if right.occupied == 0 {
					potentials++
					tile.right = true
				}
				if top.occupied == 0 {
					potentials++
					tile.top = true
				}
				if bottom.occupied == 0 {
					potentials++
					tile.bottom = true
				}
				if potentials == 2 {
					tile.occupied = potentials
					insertions++
				} else {
					tile.reset()
				}
			}
		}
	}
}

func (pcb *PCB) Extend() {
	for x := range pcb.width {
		for y := range pcb.height {
			t := pcb.getElement(x, y)
			if t.occupied >= 2 {
				continue
			}
			t.top = t.top || pcb.getElement(x, y-1).bottom
			t.bottom = t.bottom || pcb.getElement(x, y+1).top
			t.right = t.right || pcb.getElement(x+1, y).left
			t.left = t.left || pcb.getElement(x-1, y).right
			t.occupied = t.connections()
		}
	}
}

func (pcb *PCB) fillGridV2() {
	for x := range pcb.width {
		for y := range pcb.height {
			t := pcb.getElement(x, y)
			if t.occupied >= 2 {
				continue
			}
			pcb.Extend()
			potentials := make([]*Tile, 0)
			if el := pcb.getElement(x-1, y); !t.left && el.occupied < 2 {
				potentials = append(potentials, el)
			}
			if el := pcb.getElement(x+1, y); !t.right && el.occupied < 2 {
				potentials = append(potentials, el)
			}
			if el := pcb.getElement(x, y-1); !t.top && el.occupied < 2 {
				potentials = append(potentials, el)
			}
			if el := pcb.getElement(x, y+1); !t.bottom && el.occupied < 2 {
				potentials = append(potentials, el)
			}
			if len(potentials) == 0 {
				continue
			}

			np := make([]*Tile, 0)
			for _, el := range potentials {
				if el.occupied == 0 {
					np = append(np, el)
					continue
				}

				if loop := pcb.loopSize(el.x, el.y, t); loop < 0 || loop >= pcb.expected {
					np = append(np, el)
				}
			}
			potentials = np

			if len(potentials)+t.connections() == 2 {
				for _, n := range potentials {
					if n.x == x+1 {
						t.right = true
					} else if n.x == x-1 {
						t.left = true
					} else if n.y == y+1 {
						t.bottom = true
					} else {
						t.top = true
					}
				}
			}
		}
	}
}

func (pcb *PCB) loopSize(x int, y int, stop *Tile) int {
	cx := x
	cy := y
	l := 0
	prev := stop
	for {
		t := pcb.getElement(cx, cy)
		l++
		if t.occupied < 1 {
			return -1
		}
		if l > pcb.expected {
			pcb.showGrid()
			log.Panic("INFINITE LOOP CREATED")
		}
		if t == stop {
			break
		}
		if t.left && pcb.getElement(cx-1, cy) != prev {
			cx = cx - 1
		} else if t.right && pcb.getElement(cx+1, cy) != prev {
			cx = cx + 1
		} else if t.top && pcb.getElement(cx, cy-1) != prev {
			cy = cy - 1
		} else if t.bottom && pcb.getElement(cx, cy+1) != prev {
			cy = cy + 1
		} else {
			return -1
		}
		prev = t
	}
	return l
}

func (pcb *PCB) isComplete() bool {
	for _, t := range pcb.board {
		if t.bottom {
			return pcb.expected == pcb.loopSize(t.x, t.y+1, t)
		}
	}

	return false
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
	pcb := makePCB(input)
	pcb.fillGrid()
	for {
		pcb.fillGridV2()
		if pcb.isComplete() {
			break
		}
	}
	return pcb.GetPrintTime()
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
