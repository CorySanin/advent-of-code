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

//go:embed input.txt
var realData string

//go:embed input2.txt
var realData2 string

func TestSolvePuzzleBothParts(t *testing.T) {

	tests := []struct {
		name      string
		want      string
		input     string
		part2only bool
	}{
		{"example data", "dceacbed", testData, false},
		{"example data 2", "edebcaac", testData2, true},
		{"input data", "sjgdckfjgdpsdcsj", realData, false},
		{"input data, part 2", "psgcdpskfjjscdps", realData2, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := common.GetLines(strings.TrimSpace(tt.input))
			actual := solvePuzzle2(input)
			if actual != tt.want {
				t.Errorf("P2: exected %s, got %s", tt.want, actual)
			}

			if !tt.part2only {
				actual = solvePuzzle1(input)
				if actual != tt.want {
					t.Errorf("P1: exected %s, got %s", tt.want, actual)
				}
			}
		})
	}
}
