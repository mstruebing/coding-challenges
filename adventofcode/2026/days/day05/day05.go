package day05

import (
	"maps"
	"slices"

	// "maps"
	"mstruebing/aoc2026/days"
	// "slices"
	"strconv"
	"strings"
)

func init() {
	days.Register("05", days.Solution{Part1: solve1, Part2: solve2})
}

func solve1(input string) string {
	buttons := strings.Split(strings.TrimSpace(input), " ")
	values := map[int]struct{}{0: {}}

	for range 3 {
		for _, value := range slices.Collect(maps.Keys(values)) {
			for _, button := range buttons {
				switch {
				case isAppends(button):
					v, _ := strconv.Atoi(strconv.Itoa(value) + string(button[1]))
					values[v] = struct{}{}

				case isMultiplies(button):
					values[value*getCalculationValue(button)] = struct{}{}
				case isDivides(button):
					values[value/getCalculationValue(button)] = struct{}{}
				case isReplaces(button):
					str := strconv.Itoa(value)
					old := button[1:strings.Index(button, "-")]
					new := button[strings.Index(button, ">")+1 : len(button)-1]
					str = strings.ReplaceAll(str, old, new)
					v, _ := strconv.Atoi(str)
					values[v] = struct{}{}
				case isBackspace(button):
					str := strconv.Itoa(value)
					str = str[0 : len(str)-1]
					v, _ := strconv.Atoi(str)
					values[v] = struct{}{}
				case isOct(button):
					str := strconv.FormatInt(int64(value), 8)
					v, _ := strconv.Atoi(str)
					values[v] = struct{}{}
				}
			}
		}
	}

	result := 0
	for _, v := range slices.Collect(maps.Keys(values)) {
		result = result + v
	}

	return strconv.Itoa(result)
}

func solve2(input string) string {
	buttons := strings.Split(strings.TrimSpace(input), " ")
	values := map[int]struct{}{0: {}}
	prevMapKeys := 0

	for {
		amountOfKeys := len(slices.Collect(maps.Keys(values)))
		if prevMapKeys == amountOfKeys {
			break
		}

		prevMapKeys = amountOfKeys

		for _, value := range slices.Collect(maps.Keys(values)) {
			for _, button := range buttons {
				v := 0

				switch {
				case isAppends(button):
					v, _ = strconv.Atoi(strconv.Itoa(value) + string(button[1]))
				case isMultiplies(button):
					v = value * getCalculationValue(button)
				case isDivides(button):
					v = value / getCalculationValue(button)
				case isReplaces(button):
					str := strconv.Itoa(value)
					old := button[1:strings.Index(button, "-")]
					new := button[strings.Index(button, ">")+1 : len(button)-1]
					str = strings.ReplaceAll(str, old, new)
					v, _ = strconv.Atoi(str)
				case isBackspace(button):
					str := strconv.Itoa(value)
					str = str[0 : len(str)-1]
					v, _ = strconv.Atoi(str)
				case isOct(button):
					str := strconv.FormatInt(int64(value), 8)
					v, _ = strconv.Atoi(str)
				}

				if v > 9999 {
					continue
				}

				values[v] = struct{}{}
			}
		}
	}

	result := 0
	for _, v := range slices.Collect(maps.Keys(values)) {
		result = result + v
	}

	return strconv.Itoa(result)
}

func isAppends(button string) bool {
	return len(button) == 3
}

func isMultiplies(button string) bool {
	return button[1] == '*'
}

func isDivides(button string) bool {
	return button[1] == '/'
}

func getCalculationValue(button string) int {
	value, _ := strconv.Atoi(button[2 : len(button)-1])
	return value
}

func isReplaces(button string) bool {
	return strings.Contains(button, "->")
}

func isBackspace(button string) bool {
	return strings.Contains(button, "bksp")
}

func isOct(button string) bool {
	return strings.Contains(button, "oct")
}
