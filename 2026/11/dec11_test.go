package main

import (
	_ "embed"
	"strings"
	"testing"

	"git.sanin.dev/corysanin/advent-of-code/common"
)

//go:embed example1.txt
var testData string

//go:embed input.txt
var realData string

func TestSolvePuzzle1(t *testing.T) {

	tests := []struct {
		name  string
		want  int
		input string
		acc   int
	}{
		{"example 1", 3545, testData, 2026},
		{"part 2 example", 2026, testData, 412},
		{"input data", 27248337, realData, 2026},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lines := common.GetLines(strings.TrimSpace(tt.input))
			actual := solvePuzzle1(lines, tt.acc)
			if actual != tt.want {
				t.Errorf("exected %d, got %d", tt.want, actual)
			}
		})
	}
}

func TestSolvePuzzle2(t *testing.T) {

	tests := []struct {
		name   string
		want   int
		input  string
		target int
	}{
		{"example 1", 40, testData, 2026},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lines := common.GetLines(strings.TrimSpace(tt.input))
			actual := solvePuzzle2(lines, tt.target)
			if actual != tt.want {
				t.Errorf("exected %d, got %d", tt.want, actual)
			}
		})
	}
}
