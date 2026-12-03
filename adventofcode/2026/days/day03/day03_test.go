package day03

import "testing"

const example = ``

const oneSquareExample1 = `#...#
.....
.....
.....
#...#
`
const oneSquareExample2 = `.#..#
.....
.....
.#..#
.....`
const oneSquareExample3 = `.....
.....
.##..
.##..
.....`
const oneSquareExample4 = `#.###
.##.#
##.##
.#.#.
.##.#`

const twoSquareExample1 = `#..#
.##.
.##.
#..#
`
const twoSquareExample2 = `#...#
.....
..#.#
.....
#.#.#`
const twoSquareExample3 = `#...#..
.......
..#...#
.......
#...#..
.......
..#...#`
const twoSquareExample4 = `.##..
.##.#
.....
#.##.
..##.`

func TestSolve1OneSquares(t *testing.T) {
	var oneSquareExamples []string
	oneSquareExamples = append(oneSquareExamples, oneSquareExample1)
	oneSquareExamples = append(oneSquareExamples, oneSquareExample2)
	oneSquareExamples = append(oneSquareExamples, oneSquareExample3)
	oneSquareExamples = append(oneSquareExamples, oneSquareExample4)

	for i, ex := range oneSquareExamples {
		if got, want := solve1(ex), "1"; got != want {
			t.Errorf("solve1() = %q, want %q, index %d", got, want, i)
		}

	}

}

func TestSolve1TwoSquares(t *testing.T) {
	var twoSquareExamples []string
	twoSquareExamples = append(twoSquareExamples, twoSquareExample1)
	twoSquareExamples = append(twoSquareExamples, twoSquareExample2)
	twoSquareExamples = append(twoSquareExamples, twoSquareExample3)
	twoSquareExamples = append(twoSquareExamples, twoSquareExample4)

	for i, ex := range twoSquareExamples {
		if got, want := solve1(ex), "2"; got != want {
			t.Errorf("solve1() = %q, want %q, index %d", got, want, i)
		}

	}

}

func TestAdditional1(t *testing.T) {
	fiveSquareExample := `#.#.#
.....
#.#.#
.....
#.#.#`

	if got, want := solve1(fiveSquareExample), "5"; got != want {
		t.Errorf("solve1() = %q, want %q", got, want)
	}

	thirtySquareExample := `#####
#####
#####
#####
#####`

	if got, want := solve1(thirtySquareExample), "30"; got != want {
		t.Errorf("solve1() = %q, want %q", got, want)
	}

}

func TestSolve2(t *testing.T) {
	if got, want := solve2(example), "Part 2"; got != want {
		t.Errorf("solve2() = %q, want %q", got, want)
	}
}
