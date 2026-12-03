package day03

import (
	"cmp"
	"maps"
	helpers "mstruebing/aoc2026"
	"mstruebing/aoc2026/days"
	"slices"
	"strconv"
	"strings"
)

type Coords struct {
	X, Y int
}

func init() {
	days.Register("03", days.Solution{Part1: solve1, Part2: solve2})
}

func solve1(input string) string {
	result := 0
	m := createMap(input)

	coords := slices.Collect(maps.Keys(m))

	slices.SortFunc(coords, func(a, b Coords) int {
		if c := cmp.Compare(a.X, b.X); c != 0 {
			return c
		}
		return cmp.Compare(a.Y, b.Y)
	})

	for _, coord := range coords {
		rightCoords := getRightCoords(coords, coord)
		bottomCoords := getBottomCoords(coords, coord)
		rightDiffs := helpers.Map(rightCoords, func(y int) int { return y - coord.Y })
		bottomDiffs := helpers.Map(bottomCoords, func(x int) int { return x - coord.X })

		for _, bottom := range bottomDiffs {
			if slices.Contains(rightDiffs, bottom) {
				target := Coords{X: coord.X + bottom, Y: coord.Y + bottom}

				if m[target] {
					result = result + 1
				}
			}
		}
	}

	return strconv.Itoa(result)
}

func solve2(input string) string {
	return "Part 2"
}

func createMap(input string) map[Coords]bool {
	myMap := map[Coords]bool{}

	rows := strings.Split(input, "\n")

	for x, row := range rows {
		for y, char := range row {
			if char == rune('#') {
				myMap[Coords{X: x, Y: y}] = true
			}

		}
	}

	return myMap
}

func getRightCoords(coords []Coords, from Coords) []int {
	var rightCoords []int

	for _, coord := range coords {
		if coord.X > from.X {
			break
		}

		if coord.X < from.X {
			continue
		}

		if coord.Y <= from.Y {
			continue
		}

		rightCoords = append(rightCoords, coord.Y)
	}

	return rightCoords
}

func getBottomCoords(coords []Coords, from Coords) []int {
	var bottomCoords []int

	for _, coord := range coords {
		if coord.Y > from.Y {
			continue
		}

		if coord.Y < from.Y {
			continue
		}

		if coord.X <= from.X {
			continue
		}

		bottomCoords = append(bottomCoords, coord.X)
	}

	return bottomCoords
}
