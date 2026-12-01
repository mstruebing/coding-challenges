package day01

import (
	"mstruebing/aoc2026/days"
	"strconv"
	"strings"
)

func init() {
	days.Register("01", days.Solution{Part1: solve1, Part2: solve2})
}

func solve1(input string) string {
	idMap := createMap(input)
	result := 1

	for i := 0; i < 3; i++ {
		key := getHighestKey(idMap)
		result = result * key
		delete(idMap, key)
	}

	return strconv.Itoa(result)
}

func solve2(input string) string {
	idMap := createMap(input)
	result := 1

	for i := 0; i < 3; i++ {
		key := getLowestKey(idMap)
		result = result * key
		delete(idMap, key)
	}

	return strconv.Itoa(result)
}

func createMap(input string) map[int]int {
	idMap := map[int]int{}
	ids := strings.Split(input, "\n")

	for _, id := range ids {
		numId, _ := strconv.Atoi(id)
		idMap[numId] += 1
	}

	delete(idMap, 0)

	return idMap
}

func getHighestKey(input map[int]int) int {
	key := 0
	value := 0

	for k, v := range input {
		if value < v {
			value = v
			key = k
		}
	}

	return key
}

func getLowestKey(input map[int]int) int {
	key := 0
	value := -1

	for k, v := range input {
		if value > v || value == -1 {
			value = v
			key = k
		}
	}

	return key
}
