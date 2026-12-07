package day07

import (
	"fmt"
	"mstruebing/aoc2026/days"
	"sort"
	"strconv"
	"strings"
)

type Coords struct {
	X int
	Y int
}

type Map = map[string]Coords

func init() {
	days.Register("07", days.Solution{Part1: solve1, Part2: solve2})
}

func solve1(input string) string {
	myMap := Map{}
	instructions := strings.Split(strings.TrimSpace(input), "\n")

	sort.Slice(instructions, func(i, j int) bool {
		return isAt(instructions[i])
	})

	for {
		myMap = run(myMap, instructions)
		_, ok := myMap["SHOVEL"]
		if ok {
			break
		}
	}

	return fmt.Sprintf("%d,%d", myMap["SHOVEL"].X, myMap["SHOVEL"].Y)
}

func solve2(input string) string {
	return "Part 2"
}

func getKeyFromInput(input string) string {
	return strings.Split(input, " ")[0]
}

func isAt(input string) bool {
	splitted := strings.Split(input, " ")
	return splitted[1] == "is" && splitted[2] == "at"
}

func isFrom(input string) bool {
	splitted := strings.Split(input, " ")
	return splitted[1] == "is" && splitted[3] == "from"
}

func isBetween(input string) bool {
	splitted := strings.Split(input, " ")
	return splitted[1] == "is" && splitted[2] == "between" && splitted[4] == "and"
}

func getCoords(instruction string, section int) Coords {
	raw := strings.Split(instruction, " ")[section]
	splitted := strings.Split(raw, ",")

	x, _ := strconv.Atoi(splitted[0])
	y, _ := strconv.Atoi(splitted[1])

	return Coords{
		X: x,
		Y: y,
	}
}

func run(myMap Map, instructions []string) Map {
	for _, instruction := range instructions {
		key := getKeyFromInput(instruction)

		_, ok := myMap[key]
		if ok {
			continue
		}

		switch {
		case isAt(instruction):
			coords := getCoords(instruction, 3)
			myMap[key] = coords
		case isFrom(instruction):
			coords := getCoords(instruction, 2)
			fromKey := strings.Split(instruction, " ")[4]

			fromCoords, ok := myMap[fromKey]
			if !ok {
				continue
			}

			targetCoords := Coords{
				X: fromCoords.X + coords.X,
				Y: fromCoords.Y + coords.Y,
			}

			myMap[key] = targetCoords
		case isBetween(instruction):
			targetKey1 := strings.Split(instruction, " ")[3]
			targetKey2 := strings.Split(instruction, " ")[5]

			point1, ok := myMap[targetKey1]
			if !ok {
				continue
			}

			point2, ok := myMap[targetKey2]
			if !ok {
				continue
			}

			targetPoint := Coords{
				X: (point1.X + point2.X) / 2,
				Y: (point1.Y + point2.Y) / 2,
			}

			myMap[key] = targetPoint
		}

	}

	return myMap
}
