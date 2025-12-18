package part1

import (
	"bufio"
	"io"
)

func Solution(reader io.Reader) int {
	scanner := bufio.NewScanner(reader)

	diagram := make([]string, 0)
	for scanner.Scan() {
		line := scanner.Text()
		diagram = append(diagram, line)
	}

	beams := make([]int, len(diagram[0]))
	count := 0
	for i := range diagram {
		for j := 0; j < len(diagram[i]); j++ {
			if diagram[i][j] == byte('S') {
				beams[j] = 1
			} else if beams[j] == 1 && diagram[i][j] == byte('^') {
				count += 1
				beams[j] = 0
				beams[j-1] = 1
				beams[j+1] = 1
			}
		}
	}
	return count
}
