package main

import (
	"fmt"
	"log"
	"slices"
	"strings"

	"git.sanin.dev/corysanin/advent-of-code/common"
)

type coords struct {
	x int
	y int
}

func makeCoords(x int, y int) coords {
	return coords{
		x: x,
		y: y,
	}
}

func makeCoordsFromString(xy string) coords {
	cstrs := strings.Split(xy, ",")
	return makeCoords(common.ParseInt(strings.TrimLeft(cstrs[0], "+")), common.ParseInt(strings.TrimLeft(cstrs[1], "+")))
}

func (c *coords) invertCoords() *coords {
	c.x = 0 - c.x
	c.y = 0 - c.y
	return c
}

func (c *coords) toString() string {
	return fmt.Sprintf("%d,%d", c.x, c.y)
}

type instructionTokens []string

type waypoint struct {
	waypoint     string
	instructions []instructionTokens
	operandOf    []*waypoint
	dependencies []string
	location     *coords
}

func (wp *waypoint) addInstruction(tokens instructionTokens) {
	wp.instructions = append(wp.instructions, tokens)
}

func (wp *waypoint) derriveInstruction() {
	if count := len(wp.operandOf); count != 2 {
		log.Panicf("Unexpected number of operand scenarios: %d", count)
	}
	parentOp := wp.operandOf[0]
	for _, pop := range wp.operandOf {
		if len(pop.instructions) > 1 {
			parentOp = pop
		}
	}
	var opWithThis instructionTokens
	for i, instruct := range parentOp.instructions {
		if operands := getDependencies(instruct); slices.Contains(operands, wp.waypoint) {
			opWithThis = instruct
			// remove this instruction as it's not useful in this form.
			parentOp.instructions[i] = parentOp.instructions[len(parentOp.instructions)-1]
			parentOp.instructions = parentOp.instructions[:len(parentOp.instructions)-1]
			break
		}
	}
	if len(opWithThis) < 3 {
		return
	}
	if opWithThis[2] == "between" {
		wp.addInstruction(common.GetTokens(fmt.Sprintf("%s is beyond %s and %s", wp.waypoint, opWithThis[3], parentOp.waypoint)))
		wp.dependencies = append(wp.dependencies, opWithThis[3]) // must be before parentOp.waypoint
	} else {
		c := makeCoordsFromString(opWithThis[2])
		c.invertCoords()
		wp.addInstruction(common.GetTokens(fmt.Sprintf("%s is %s from %s", wp.waypoint, c.toString(), parentOp.waypoint)))
	}
	i := slices.Index(parentOp.dependencies, wp.waypoint)
	parentOp.dependencies[i] = parentOp.dependencies[len(parentOp.dependencies)-1]
	parentOp.dependencies = parentOp.dependencies[:len(parentOp.dependencies)-1]
	wp.dependencies = append(wp.dependencies, parentOp.waypoint)
}

type instuctionManager struct {
	instructionMap map[string]*waypoint
	destination    string
	queue          []*waypoint
}

func makeIM(destination string) instuctionManager {
	return instuctionManager{
		instructionMap: make(map[string]*waypoint),
		destination:    destination,
		queue:          make([]*waypoint, 0),
	}
}

func (im *instuctionManager) getOrMakeWaypoint(name string) *waypoint {
	if name == "PDWP" {
		log.Print("HEY")
	}
	if wp, exists := im.instructionMap[name]; exists {
		return wp
	}
	wp := waypoint{
		waypoint:     name,
		instructions: make([]instructionTokens, 0),
		operandOf:    make([]*waypoint, 0),
		dependencies: make([]string, 0),
		location:     nil,
	}
	im.instructionMap[name] = &wp
	return &wp
}

func (im *instuctionManager) registerDependencies(wp *waypoint, newDeps []string) {
	for _, dep := range newDeps {
		dwp := im.getOrMakeWaypoint(dep)
		dwp.operandOf = append(dwp.operandOf, wp)
		wp.dependencies = append(wp.dependencies, dep)
	}
}

func (im *instuctionManager) parse(lines []string) {
	for _, line := range lines {
		tokens := instructionTokens(common.GetTokens(line))
		wp := im.getOrMakeWaypoint(tokens[0])
		wp.addInstruction(tokens)
		im.registerDependencies(wp, getDependencies(tokens))
		if len(wp.dependencies) == 0 {
			c := makeCoordsFromString(tokens[3])
			wp.location = &c
			continue
		}

	}
	wanted := []string{im.destination}
	for len(wanted) > 0 {
		key := wanted[0]
		wanted = wanted[1:]
		l := im.getOrMakeWaypoint(key)
		if len(l.instructions) == 0 {
			l.derriveInstruction()
		}
		wanted = append(wanted, l.dependencies...)
		im.queue = append([]*waypoint{l}, im.queue...)
	}
}

func (im *instuctionManager) locate() string {
	skipped := im.queue
	remInstructions := make([]*waypoint, 0)
	for len(skipped) > 0 {
		remInstructions = skipped
		skipped = make([]*waypoint, 0)
		for len(remInstructions) > 0 {
			op := remInstructions[0]
			remInstructions = remInstructions[1:]
			if op.location != nil {
				continue
			}

			if length := len(op.instructions); length != 1 {
				log.Panicf("multiple instructions for %s during locate(): %d", op.waypoint, length)
			}
			instruct := op.instructions[0]

			deps := op.dependencies
			missing := []string{}
			for _, dep := range deps {
				if depOp := im.getOrMakeWaypoint(dep); depOp.location == nil {
					missing = append(missing, dep)
				}
			}
			if len(missing) > 0 {
				log.Printf("skipped: %s (need %s)", strings.Join(instruct, " "), strings.Join(missing, ", "))
				skipped = append(skipped, op)
				continue
			}
			switch instruct[2] {
			case "between":
				operand1 := im.getOrMakeWaypoint(deps[0]).location
				operand2 := im.getOrMakeWaypoint(deps[1]).location
				location := makeCoords((operand1.x+operand2.x)/2, (operand1.y+operand2.y)/2)
				op.location = &location
			case "beyond": // instruction I made up to solve part 2
				operand1 := im.getOrMakeWaypoint(deps[0]).location
				operand2 := im.getOrMakeWaypoint(deps[1]).location
				diff := makeCoords(operand2.x-operand1.x, operand2.y-operand1.y)
				location := makeCoords(operand2.x+diff.x, operand2.y+diff.y)
				op.location = &location
			default:
				coordAdd := makeCoordsFromString(instruct[2])
				operand := im.getOrMakeWaypoint(deps[0]).location
				location := makeCoords(operand.x+coordAdd.x, operand.y+coordAdd.y)
				op.location = &location
			}
		}
	}
	destination := im.getOrMakeWaypoint(im.destination).location
	return destination.toString()
}

func getDependencies(tokens []string) []string {
	switch tokens[2] {
	case "at":
		return []string{}
	case "between":
		return []string{tokens[3], tokens[5]}
	case "beyond":
		return []string{tokens[3], tokens[5]}
	}
	return []string{tokens[4]}
}

func getRelevantInstuctions(input []string, needle string) [][]string {
	instuctionsByEl := make(map[string][]string)
	for _, line := range input {
		tokens := common.GetTokens(line)
		if existing, exists := instuctionsByEl[tokens[0]]; exists {
			log.Printf("multiple  values for %s:\n%s\n%s\n", tokens[0], strings.Join(existing, " "), line)
		}
		instuctionsByEl[tokens[0]] = tokens
	}
	wanted := []string{needle}
	result := [][]string{}
	for len(wanted) > 0 {
		key := wanted[0]
		wanted = wanted[1:]
		l := instuctionsByEl[key]
		if l == nil {
			continue
		}
		needed := getDependencies(l)
		result = append([][]string{l}, result...)
		for _, dep := range needed {
			wanted = append(wanted, dep)
		}
	}
	return result
}

func findElement(input []string, needle string) string {
	skipped := getRelevantInstuctions(input, needle)
	remInstructions := make([][]string, 0)
	locations := make(map[string]coords)
	for len(skipped) > 0 {
		remInstructions = skipped
		skipped = make([][]string, 0)
		for len(remInstructions) > 0 {
			op := remInstructions[0]
			remInstructions = remInstructions[1:]
			if op[2] == "at" {
				locations[op[0]] = makeCoordsFromString(op[3])
				continue
			}
			deps := getDependencies(op)
			if op[2] == "between" {
				operand1 := locations[deps[0]]
				operand2 := locations[deps[1]]
				locations[op[0]] = makeCoords((operand1.x+operand2.x)/2, (operand1.y+operand2.y)/2)
			} else {
				coordAdd := makeCoordsFromString(op[2])
				operand := locations[deps[0]]
				locations[op[0]] = makeCoords(operand.x+coordAdd.x, operand.y+coordAdd.y)
			}
		}
	}
	destination := locations[needle]
	return fmt.Sprintf("%d,%d", destination.x, destination.y)
}

func solvePuzzle1(input []string) string {
	im := makeIM("SHOVEL")
	im.parse(input)
	return im.locate()
}

func solvePuzzle2(input []string) string {
	im := makeIM("X")
	im.parse(input)
	return im.locate()
}

func main() {
	lines := common.GetLines(common.ReadFile())
	timer := common.StartTime()
	log.Printf("answer 1: %s", solvePuzzle1(lines))
	timer.AndTime()
	timer = common.StartTime()
	log.Printf("answer 2: %s", solvePuzzle2(lines))
	timer.AndTime()
}
