package main

import (
	_ "embed"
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
	}{
		{"example data", 4268, testData},
		{"test 1", 6511, "[bksp] [1->9] [/2] [oct] [3] [2] [*9] [*5]"},
		{"test 2", 17944, "[0->9] [1->9] [/2] [oct] [3] [2] [*9] [*5]"},
		{"test 3", 17670, "[0->9] [bksp] [/2] [oct] [3] [2] [*9] [*5]"},
		{"test 4", 17737, "[0->9] [bksp] [1->9] [oct] [3] [2] [*9] [*5]"},
		{"test 5", 17234, "[0->9] [bksp] [1->9] [/2] [3] [2] [*9] [*5]"},
		{"test 6", 7219, "[0->9] [bksp] [1->9] [/2] [oct] [2] [*9] [*5]"},
		{"test 7", 7744, "[0->9] [bksp] [1->9] [/2] [oct] [3] [*9] [*5]"},
		{"test 8", 10772, "[0->9] [bksp] [1->9] [/2] [oct] [3] [2] [*5]"},
		{"test 9", 13934, "[0->9] [bksp] [1->9] [/2] [oct] [3] [2] [*9]"},
		{"input", 17952, realData},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual := solvePuzzle1(common.GetTokens(common.GetLines(tt.input)[0]))
			if actual != tt.want {
				t.Errorf("exected %d, got %d", tt.want, actual)
			}
		})
	}
}

func TestSolvePuzzle2(t *testing.T) {

	tests := []struct {
		name  string
		want  int
		input string
	}{
		{"example data", 35332647, testData},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual := solvePuzzle2(common.GetTokens(common.GetLines(tt.input)[0]))
			if actual != tt.want {
				t.Errorf("exected %d, got %d", tt.want, actual)
			}
		})
	}
}
