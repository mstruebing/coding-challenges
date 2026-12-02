package day02

import (
	"mstruebing/aoc2026/days"
	"strconv"
	"strings"
)

func init() {
	days.Register("02", days.Solution{Part1: solve1, Part2: solve2})
}

// Map colors
// r -> [0, 2, 3]

const pattern = "roygbv"

func solve1(input string) string {
	result := 0

	hack := pattern + pattern
	currentColor := "r"

	for _, targetColor := range strings.TrimSpace(input) {
		_, nextPattern, _ := strings.Cut(hack, currentColor)
		currentColor = string(targetColor)

		result = result + strings.Index(nextPattern, string(targetColor)) + 1

	}

	return strconv.Itoa(result)
}

func solve2(input string) string {
	return solve1(rearrange(input))
}

func rearrange(input string) string {
	movedInput := ""

	rCount := strings.Count(input, "r")
	oCount := strings.Count(input, "o")
	yCount := strings.Count(input, "y")
	gCount := strings.Count(input, "g")
	bCount := strings.Count(input, "b")
	vCount := strings.Count(input, "v")

	movedInput = strings.Repeat("r", rCount)
	movedInput = movedInput + strings.Repeat("v", vCount)
	movedInput = movedInput + strings.Repeat("b", bCount)
	movedInput = movedInput + strings.Repeat("g", gCount)
	movedInput = movedInput + strings.Repeat("y", yCount)
	movedInput = movedInput + strings.Repeat("o", oCount)

	return movedInput
}
