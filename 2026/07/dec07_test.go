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
		want  string
		input string
	}{
		{"example data", "10185,13797", testData},
		{"example data", "13456,19556", realData},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual := solvePuzzle1(common.GetLines(strings.TrimSpace(tt.input)))
			if actual != tt.want {
				t.Errorf("exected %s, got %s", tt.want, actual)
			}
		})
	}
}
