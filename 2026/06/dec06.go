package main

import (
	"log"
	"math"
	"strings"

	"git.sanin.dev/corysanin/advent-of-code/common"
)

type lightManager struct {
	lights map[string]*light
}

type light struct {
	id        string
	connected []*light
	located   bool
}

func (l *light) isCorner() bool {
	return len(l.connected) == 2
}

func (l *light) isTouchingLocated(strict bool) bool {
	if !strict && len(l.connected) < 4 {
		return true
	}
	locCount := 0
	for _, light := range l.connected {
		if (*light).located {
			locCount++
		}
	}
	return locCount > 1
}

func (l *light) link(spoke *light) {
	l.connected = append(l.connected, spoke)
	spoke.connected = append(spoke.connected, l)
}

func makeLightManager(lines []string) lightManager {
	lm := lightManager{
		lights: make(map[string]*light),
	}
	lm.createLights(lines)
	return lm
}

func makeLight(id string) *light {
	return &light{
		id:        id,
		connected: make([]*light, 0),
	}
}

func (lm *lightManager) getLight(id string) *light {
	l, exists := lm.lights[id]
	if exists {
		return l
	}
	light := makeLight(id)
	lm.lights[id] = light
	return light
}

func (lm *lightManager) createLights(lines []string) {
	for _, line := range lines {
		lr := strings.Split(line, "-")
		hub := lm.getLight(lr[0])
		spokes := strings.Split(lr[1], ",")
		for _, spoke := range spokes {
			hub.link(lm.getLight(spoke))
		}
	}
}

func (lm *lightManager) findCorner() *light {
	for _, l := range lm.lights {
		if (*l).isCorner() {
			return l
		}
	}
	panic("This square has no corners!")
}

func (lm *lightManager) findCenter() *light {
	count := len(lm.lights)
	width := math.Sqrt(float64(count))
	firstCorner := lm.findCorner()
	firstCorner.located = true
	current := firstCorner
	for i := 0; i < count/2; i++ {
		log.Printf("%s", current.id)
		next := current
		for _, l := range current.connected {
			if !l.located {
				next = l
				if l.isTouchingLocated(i >= int(width)) {
					break
				}
			}
		}
		next.located = true
		current = next
	}
	return current
}

func solvePuzzle1(lines []string) int {
	lm := makeLightManager(lines)
	center := lm.findCenter()
	return common.ParseInt((*center).id)
}

// func solvePuzzle2(input []string) int {
// }

func main() {
	lines := common.GetLines(strings.TrimSpace(common.ReadFile()))
	timer := common.StartTime()
	log.Printf("answer 1: %d", solvePuzzle1(lines))
	timer.AndTime()
	// timer = common.StartTime()
	// log.Printf("answer 2: %d", solvePuzzle2()
	// timer.AndTime()
}
