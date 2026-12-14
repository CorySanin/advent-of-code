package main

import (
	"log"
	"strings"

	"git.sanin.dev/corysanin/advent-of-code/common"
)

const (
	SHELTER = rune('S')
	BOBOT   = rune('@')
	CRYSTAL = rune('#')
	PATH    = rune('.')
)

type coords struct {
	x int
	y int
}

type cell struct {
	Type                rune
	PathToShelter       string
	DistanceFromShelter int
}

func makeCell(r rune) *cell {
	dist := -1
	if r == SHELTER {
		dist = 0
	}
	return new(cell{
		Type:                r,
		PathToShelter:       "0",
		DistanceFromShelter: dist,
	})
}

type maze struct {
	cells    [][]*cell
	bobots   []*coords
	shelters []*coords
	paths    []string
}

func MakeMaze(lines []string) *maze {
	m := new(maze{
		cells:    make([][]*cell, 0),
		bobots:   make([]*coords, 0),
		shelters: make([]*coords, 0),
		paths:    make([]string, 0),
	})
	for range lines[0] {
		m.cells = append(m.cells, make([]*cell, 0))
	}
	for y, line := range lines {
		for x, ch := range line {
			m.cells[x] = append(m.cells[x], makeCell(ch))
			switch ch {
			case BOBOT:
				m.bobots = append(m.bobots, new(coords{
					x: x,
					y: y,
				}))
			case SHELTER:
				m.shelters = append(m.shelters, new(coords{
					x: x,
					y: y,
				}))
			}
		}
	}
	return m
}

func (m *maze) solveMaze() int {
	for _, shelt := range m.shelters {
		queue := []*coords{shelt}
		for len(queue) > 0 {
			cur := queue[0]
			queue = queue[1:]
			cell := m.cells[cur.x][cur.y]
			if cell.Type == BOBOT {
				break
			}
			newCoords := make([]*coords, 0)
			if c := m.cells[cur.x-1][cur.y]; c.Type != CRYSTAL && c.DistanceFromShelter == -1 {
				newCoords = append(newCoords, new(coords{
					x: cur.x - 1,
					y: cur.y,
				}))
			}
			if c := m.cells[cur.x+1][cur.y]; c.Type != CRYSTAL && c.DistanceFromShelter == -1 {
				newCoords = append(newCoords, new(coords{
					x: cur.x + 1,
					y: cur.y,
				}))
			}
			if c := m.cells[cur.x][cur.y-1]; c.Type != CRYSTAL && c.DistanceFromShelter == -1 {
				newCoords = append(newCoords, new(coords{
					x: cur.x,
					y: cur.y - 1,
				}))
			}
			if c := m.cells[cur.x][cur.y+1]; c.Type != CRYSTAL && c.DistanceFromShelter == -1 {
				newCoords = append(newCoords, new(coords{
					x: cur.x,
					y: cur.y + 1,
				}))
			}
			for _, c := range newCoords {
				m.cells[c.x][c.y].DistanceFromShelter = cell.DistanceFromShelter + 1
				queue = append(queue, c)
			}
		}
	}

	result := 0
	for _, bot := range m.bobots {
		result += m.cells[bot.x][bot.y].DistanceFromShelter
	}
	return result
}

func solvePuzzle1(areas []string) int {
	product := 1
	for _, area := range areas {
		if len(area) == 0 {
			continue
		}
		lines := strings.Split(strings.TrimSpace(area), "\n")
		maze := MakeMaze(lines)
		product = product * maze.solveMaze()
	}
	return product
}

func solvePuzzle2(lines []string) int {
	return len(lines)
}

func getAreas(str string) []string {
	return strings.Split(strings.TrimSpace(str), "\n\n")
}

func main() {
	areas := getAreas(common.ReadFile())
	timer := common.StartTime()
	log.Printf("answer 1: %d", solvePuzzle1(areas))
	timer.AndTime()
	timer = common.StartTime()
	log.Printf("answer 2: %d", solvePuzzle2(areas))
	timer.AndTime()
}
