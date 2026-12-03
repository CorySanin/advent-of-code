package main

import (
	_ "embed"
	"strings"
	"testing"
)

//go:embed example0.txt
var testData0 string

//go:embed example1.txt
var testData1 string

//go:embed example2.txt
var testData2 string

//go:embed example3.txt
var testData3 string

//go:embed example10.txt
var testData10 string

//go:embed input.txt
var realData string

func TestSolvePuzzle1(t *testing.T) {

	tests := []struct {
		name  string
		want  int
		input string
	}{
		{"example data 0", 16, testData0},
		{"example data 1", 11, testData1},
		{"example data 2", 30, testData2},
		{"example data 3", 35, testData3},
		{"real data", 3527, realData},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual := solvePuzzle1(strings.TrimSpace(tt.input))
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
		{"example data 10", 32, testData10},
		{"real data", 5851, realData},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual := solvePuzzle1(solvePuzzle2(strings.TrimSpace(tt.input)))
			if actual != tt.want {
				t.Errorf("exected %d, got %d", tt.want, actual)
			}
		})
	}
}
