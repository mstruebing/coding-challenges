package day04

import (
	"bytes"
	"mstruebing/aoc2026/days"
	"strconv"
	"strings"
)

func init() {
	days.Register("04", days.Solution{Part1: solve1, Part2: solve2})
}

func solve1(input string) string {
	total := 0

	for line := range bytes.SplitSeq(bytes.TrimSpace([]byte(input)), []byte("\n")) {
		total += minLength(line)
	}

	return strconv.Itoa(total)
}

func solve2(input string) string {
	joinedBarcodes := []byte(strings.Join(strings.Split(strings.TrimSpace(input), "\n"), ""))
	return strconv.Itoa(minLength(joinedBarcodes))
}

func minLength(line []byte) int {
	for p := 1; p <= len(line); p++ {
		pattern := make([]byte, p)
		ok := true

		for i, ch := range line {
			if ch == '?' {
				continue
			}

			slot := i % p

			if pattern[slot] == 0 {
				pattern[slot] = ch
			} else if pattern[slot] != ch {
				ok = false
				break
			}
		}

		if ok {
			return p
		}
	}

	return len(line)
}
