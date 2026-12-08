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
		want  string
		input string
	}{
		{"example data", "dceacbed", testData},
		{"input data", "sjgdckfjgdpsdcsj", realData},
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
