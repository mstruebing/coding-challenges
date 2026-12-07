package day07

import "testing"

const example = `A is at 10606,13707
B is +17,-161 from A
C is -91,+60 from D
E is at 10379,13888
G is +0,-0 from H
SHOVEL is between F and C
F is at 9960,13817
D is between E and B`

func TestSolve1(t *testing.T) {
	if got, want := solve1(example), "10185,13797"; got != want {
		t.Errorf("solve1() = %q, want %q", got, want)
	}
}

func TestSolve2(t *testing.T) {
	if got, want := solve2(example), "Part 2"; got != want {
		t.Errorf("solve2() = %q, want %q", got, want)
	}
}
