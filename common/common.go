package common

import (
	"log"
	"os"
	"strings"
)

func Check(e error) {
	if e != nil {
		panic(e)
	}
}

func ReadFile() string {
	args := os.Args[1:]
	if len(args) == 0 {
		log.Fatalf("Requires one input arg")
	}
	dat, err := os.ReadFile(args[0])
	Check(err)
	return strings.TrimSpace(string(dat))
}

func GetLines(input string) []string {
	return strings.Split(input, "\n")
}
