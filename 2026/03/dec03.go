package main

import (
	"log"

	"git.sanin.dev/corysanin/advent-of-code/common"
)

type forest struct {
	width  int
	height int
	trees  []string
}

func (f *forest) treeExists(row int, col int) bool {
	if row >= f.height || row < 0 || col >= f.width || col < 0 {
		return false
	}
	return []rune(f.trees[row])[col] == rune('#')
}

func (f *forest) squareExists(row int, col int, size int, rotation int) bool {
	right := col + size
	bottom := row + size
	pointrow := row - rotation
	pointcol := right
	return f.treeExists(pointrow, pointcol) && f.treeExists(bottom, col+rotation) && f.treeExists(pointrow+size, pointcol+rotation)
}

func (f *forest) countSquares(row int, col int) int {
	if !f.treeExists(row, col) {
		return 0
	}
	squareFormations := 0
	for size := 1; row+size < f.height && col+size < f.width; size++ {
		squareExists := f.squareExists(row, col, size, 0)
		if squareExists {
			squareFormations++
		}
	}
	return squareFormations
}

func (f *forest) countSquaresWithRotation(row int, col int) int {
	if !f.treeExists(row, col) {
		return 0
	}
	squareFormations := 0
	for size := 1; row+size < f.height && col+size < f.width; size++ {
		for r := 0; row-r >= 0 && col+r < f.width; r++ {
			if f.squareExists(row, col, size, r) {
				squareFormations++
			}
		}
	}

	return squareFormations
}

func solvePuzzle1(lines []string) int {
	forest := forest{
		width:  len(lines[0]),
		height: len(lines),
		trees:  lines,
	}

	squareFormations := 0

	for row, line := range lines {
		for col := range line {
			squareFormations += forest.countSquares(row, col)
		}
	}
	return squareFormations
}

func solvePuzzle2(lines []string) int {
	forest := forest{
		width:  len(lines[0]),
		height: len(lines),
		trees:  lines,
	}

	squareFormations := 0

	for row, line := range lines {
		for col := range line {
			squareFormations += forest.countSquaresWithRotation(row, col)
		}
	}
	return squareFormations
}

func main() {
	lines := common.GetLines(common.ReadFile())
	log.Printf("answer 1: %d", solvePuzzle1(lines))
	log.Printf("answer 2: %d", solvePuzzle2(lines))
}
