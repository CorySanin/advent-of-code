package main

import (
	_ "embed"
	"testing"

	"git.sanin.dev/corysanin/advent-of-code/common"
)

//go:embed example.txt
var testData string

//go:embed input.txt
var realData string

func TestSolvePuzzle1(t *testing.T) {

	tests := []struct {
		name  string
		want  int
		input string
	}{
		{"example data", 186276, testData},
		{"real data", 485695285, realData},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual := solvePuzzle1(common.GetLines(tt.input))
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
		{"example data", 193050, testData},
		{"real data", 104035328, realData},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual := solvePuzzle2(common.GetLines(tt.input))
			if actual != tt.want {
				t.Errorf("exected %d, got %d", tt.want, actual)
			}
		})
	}
}
