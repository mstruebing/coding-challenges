package dayXX

import "testing"

const example = ``

func TestSolve1(t *testing.T) {
	if got, want := solve1(example), "Part 1"; got != want {
		t.Errorf("solve1() = %q, want %q", got, want)
	}
}

func TestSolve2(t *testing.T) {
	if got, want := solve2(example), "Part 2"; got != want {
		t.Errorf("solve2() = %q, want %q", got, want)
	}
}
