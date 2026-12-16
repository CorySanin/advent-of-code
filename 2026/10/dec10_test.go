package main

import (
	_ "embed"
	"testing"
)

//go:embed example1.txt
var testData string

//go:embed example2.txt
var testData2 string

//go:embed input.txt
var realData string

func TestSolvePuzzle1(t *testing.T) {

	tests := []struct {
		name  string
		want  int
		input string
	}{
		{"example, single area", 28, testData},
		{"example, multi area", 48384, testData2},
		{"input data", 41733120000, realData},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			areas := getAreas(tt.input)
			actual := solvePuzzle1(areas)
			if actual != tt.want {
				t.Errorf("exected %d, got %d", tt.want, actual)
			}
		})
	}
}
