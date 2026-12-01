package days

type Solution struct {
	Part1 func(input string) string
	Part2 func(input string) string
}

var registry = map[string]Solution{}

func Register(day string, s Solution) {
	registry[day] = s
}

func Get(day string) (Solution, bool) {
	s, ok := registry[day]
	return s, ok
}
