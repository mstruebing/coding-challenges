package day05

import "testing"

const example = `[9] [*9] [/2] [1->9] [oct] [bksp]`

func TestSolve1(t *testing.T) {
	if got, want := solve1(example), "4268"; got != want {
		t.Errorf("solve1() = %q, want %q", got, want)
	}
}

func TestSolve2(t *testing.T) {
	if got, want := solve2(example), "35332647"; got != want {
		t.Errorf("solve2() = %q, want %q", got, want)
	}
}
