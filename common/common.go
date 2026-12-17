package common

import (
	"log"
	"os"
	"strconv"
	"strings"
	"time"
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

func GetTokens(input string) []string {
	return strings.Split(input, " ")
}

func ReadIni(input []string, delimiter string) map[string]string {
	ini := make(map[string]string)
	for _, line := range input {
		parts := strings.Split(line, delimiter)
		if len(parts) != 2 {
			log.Fatalf("malformed ini line: %s", line)
		}
		ini[parts[0]] = strings.TrimSpace(parts[1])
	}
	return ini
}

func ParseInt(str string) int {
	i, err := strconv.Atoi(str)
	Check(err)
	return i
}

func Min(a int, b int) int {
	if a < b {
		return a
	}
	return b
}

func Max(a int, b int) int {
	if a > b {
		return a
	}
	return b
}

type TimeGuy struct {
	startTime time.Time
}

func StartTime() TimeGuy {
	t := TimeGuy{}
	t.Reset()
	return t
}

func (t *TimeGuy) Reset() {
	t.startTime = time.Now()
}

func (t *TimeGuy) AndTime() {
	now := time.Now()
	log.Printf("took %dms", now.Sub(t.startTime).Milliseconds())
}

func PadString(str string, minWidth int) string {
	if len(str) >= minWidth {
		return str
	}
	padding := make([]rune, 0)
	for len(padding)+len(str) < minWidth {
		padding = append(padding, rune(' '))
	}
	return string(padding) + str
}
