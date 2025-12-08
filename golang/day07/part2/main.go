package part2

import (
	"bufio"
	"io"
	"strings"
)

func traverse(diagram *[][]byte, i, j int, memo *[][]int) int {
	if i >= len(*diagram) {
		return 1
	}

	if (*memo)[i][j] > 0 {
		return (*memo)[i][j]
	}
	pos := (*diagram)[i][j]
	if pos == byte('^') {
		count := traverse(diagram, i, j-1, memo) + traverse(diagram, i, j+1, memo)
		(*memo)[i][j] = count
		return count
	}
	return traverse(diagram, i+1, j, memo)
}

func Solution(reader io.Reader) int {
	scanner := bufio.NewScanner(reader)

	diagram := [][]byte{}
	for scanner.Scan() {
		line := []byte(scanner.Text())
		diagram = append(diagram, line)
	}

	start := strings.Index(string(diagram[0]), "S")
	memo := make([][]int, 0, len(diagram))
	for range diagram {
		memo = append(memo, make([]int, len(diagram[0])))
	}
	return traverse(&diagram, 0, start, &memo)
}
