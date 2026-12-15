package main

import (
	_ "embed"
	"strings"
	"testing"

	"git.sanin.dev/corysanin/advent-of-code/common"
)

//go:embed example1.txt
var testData string

//go:embed example2.txt
var testData2 string

//go:embed example3.txt
var testData3 string

//go:embed input.txt
var realData string

func TestSolvePuzzle1(t *testing.T) {

	tests := []struct {
		name  string
		want  int
		input string
	}{
		{"example data", 290521, testData},
		{"example data 2", 50104, testData2},
		{"example data 3", 1853455, testData3},
		{"input data", 7958330233, realData},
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
		{"example data", 662985, testData},
		{"example data 2", 50104, testData2},
		{"example data 3", 2663193, testData3},
		{"input data", 8738057346, realData},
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
