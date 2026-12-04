package templateday

type AdventDay interface {
	Part1Problem() string
	Part1Input() string
	Part1Solution() string
	Part1TestInput() string
	Part1TestSolution() string
	Part2Problem() string
	Part2Input() string
	Part2Solution() string
	Part2TestInput() string
	Part2TestSolution() string
}

type templateDay struct{}

func (t templateDay) Part1Problem() string {
	return `
This is another test.	
`
}

func (t templateDay) Part1TestInput() string {
	return "1, 2, 3, 4"
}

func (t templateDay) Part1TestSolution() string {
	return `
This is a test solution	
`
}

func (t templateDay) Part1Input() string {
	return "1, 2, 3, 4"
}

func (t templateDay) Part1Solution() string {
	return `
This is a test solution	
`
}

func (t templateDay) Part2Problem() string {
	return `
This is another test.	
`
}

func (t templateDay) Part2TestInput() string {
	return "1, 2, 3, 4"
}

func (t templateDay) Part2TestSolution() string {
	return `
This is a test solution	
`
}

func (t templateDay) Part2Input() string {
	return "1, 2, 3, 4"
}

func (t templateDay) Part2Solution() string {
	return `
This is a test solution	
`
}
