package day01

import "testing"

const example = `57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76`

func TestSolve1(t *testing.T) {
	if got, want := solve1(example), "186276"; got != want {
		t.Errorf("solve1() = %q, want %q", got, want)
	}
}

func TestSolve2(t *testing.T) {
	if got, want := solve2(example), "193050"; got != want {
		t.Errorf("solve2() = %q, want %q", got, want)
	}
}
