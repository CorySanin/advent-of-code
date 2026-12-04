package main

import (
	_ "embed"
	"strings"
	"testing"

	"git.sanin.dev/corysanin/advent-of-code/common"
)

//go:embed example1.txt
var testData1 string

//go:embed input.txt
var inputData string

func TestGetEfficientSequenceLength(t *testing.T) {
	tests := []struct {
		name  string
		want  int
		input string
	}{
		{"no missing colors", 3, "rgbrgbrgbr"},
		{"outside missing color", 2, "?rv"},
		{"inside missing colors", 5, "o??v???y"},
		{"inside and outside missing colors", 4, "??bg?v??"},
		{"outside missing color (singlular)", 1, "??b?????"},
		{"whatever you want!", 1, "???"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual := getEfficientSequenceLength(tt.input)
			if actual != tt.want {
				t.Errorf("exected %d, got %d", tt.want, actual)
			}
		})
	}
}

func TestSolvePuzzle1(t *testing.T) {
	tests := []struct {
		name  string
		want  int
		input string
	}{
		{"example data 1", 16, testData1},
		{"input data", 7979, inputData},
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
		{"example data 1", 16, "rro???g?g?????r???????g???yy?v?o???vb?g???y??v?or????r?o????????r??v?r"},
		{"input data", 1724, inputData},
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
