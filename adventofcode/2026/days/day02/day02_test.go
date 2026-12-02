package day02

import "testing"

func TestSolve1(t *testing.T) {
	if got, want := solve1("obbvb"), "16"; got != want {
		t.Errorf("solve1() = %q, want %q", got, want)
	}

	if got, want := solve1("roygbv"), "11"; got != want {
		t.Errorf("solve1() = %q, want %q", got, want)
	}

	if got, want := solve1("vbgyor"), "30"; got != want {
		t.Errorf("solve1() = %q, want %q", got, want)
	}

	if got, want := solve1("vvvvvv"), "35"; got != want {
		t.Errorf("solve1() = %q, want %q", got, want)
	}
}

func TestRearrange(t *testing.T) {
	if got, want := rearrange("rybryb"), "rrbbyy"; got != want {
		t.Errorf("solve2() = %q, want %q", got, want)
	}

	if got, want := rearrange("vrvbvg"), "rvvvbg"; got != want {
		t.Errorf("solve2() = %q, want %q", got, want)
	}
}

func TestSolve2(t *testing.T) {
	if got, want := solve2("rybryb"), "32"; got != want {
		t.Errorf("solve2() = %q, want %q", got, want)
	}

	if got, want := solve2("vrvbvg"), "33"; got != want {
		t.Errorf("solve2() = %q, want %q", got, want)
	}

	if got, want := solve2("groovyyoyo"), "55"; got != want {
		t.Errorf("solve2() = %q, want %q", got, want)
	}

	if got, want := solve2("roygbvroygbvroygbv"), "103"; got != want {
		t.Errorf("solve2() = %q, want %q", got, want)
	}

}
