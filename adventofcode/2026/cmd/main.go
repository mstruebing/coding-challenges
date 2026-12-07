package main

import (
	"fmt"
	"os"
	"time"

	"mstruebing/aoc2026/days"
	_ "mstruebing/aoc2026/days/day01"
	_ "mstruebing/aoc2026/days/day02"
	_ "mstruebing/aoc2026/days/day03"
	_ "mstruebing/aoc2026/days/day04"
	_ "mstruebing/aoc2026/days/day05"
	_ "mstruebing/aoc2026/days/day07"
)

func main() {
	args := os.Args[1:]

	if len(args) == 0 {
		fmt.Println("Please provide a day")
		return
	}

	day := args[0]
	if len(day) == 1 {
		day = "0" + day
	}

	sol, ok := days.Get(day)
	if !ok {
		fmt.Fprintf(os.Stderr, "day %s not implemented\n", day)
		os.Exit(1)
	}

	input, err := getInput(day)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to get input: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Running day:", day)
	run("Part 1", sol.Part1, input)
	run("Part 2", sol.Part2, input)
}

func run(name string, fn func(string) string, input string) {
	start := time.Now()
	result := fn(input)
	fmt.Printf("%s: %s (%s)\n", name, result, time.Since(start))
}

func getInputFilePath(day string) string {
	return fmt.Sprintf("inputs/day%s.txt", day)
}

func getInput(day string) (string, error) {
	data, err := os.ReadFile(getInputFilePath(day))
	if err != nil {
		return "", fmt.Errorf("failed to read input file: %w", err)
	}

	return string(data), nil
}
