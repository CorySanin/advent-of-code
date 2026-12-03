package main

import (
	_ "embed"
	"strings"
	"testing"

	"git.sanin.dev/corysanin/advent-of-code/common"
)

//go:embed example1.txt
var testData1 string

//go:embed example2.txt
var testData2 string

//go:embed example3.txt
var testData3 string

//go:embed example11.txt
var testData11 string

//go:embed example12.txt
var testData12 string

//go:embed example13.txt
var testData13 string

//go:embed input.txt
var realData string

func TestSolvePuzzle1(t *testing.T) {
	tests := []struct {
		name  string
		want  int
		input string
	}{
		{"example data 1", 1, testData1},
		{"example data 2", 1, testData2},
		{"example data 3", 1, testData3},
		{"real data", 387, realData},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual := solvePuzzle1(common.GetLines(strings.TrimSpace(tt.input)))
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
		{"example data 11", 1, testData11},
		{"example data 12", 6, testData12},
		{"example data 13", 5, testData13},
		{"real data", 1916, realData},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual := solvePuzzle2(common.GetLines(strings.TrimSpace(tt.input)))
			if actual != tt.want {
				t.Errorf("exected %d, got %d", tt.want, actual)
			}
		})
	}
}
