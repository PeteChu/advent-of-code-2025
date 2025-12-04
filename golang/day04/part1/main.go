package part1

import (
	"bufio"
	"bytes"
	"io"
)

func Solution(reader io.Reader) int {
	scanner := bufio.NewScanner(reader)

	grid := [][]byte{}

	scanner.Scan()
	line := scanner.Text()

	padding := make([]byte, len(line)+2)
	grid = append(grid, padding)
	grid = append(grid, []byte("\x00"+line+"\x00"))
	for scanner.Scan() {
		line := scanner.Text()
		grid = append(grid, []byte("\x00"+line+"\x00"))
	}
	grid = append(grid, padding)
	removed := 0
	for i := 1; i < len(grid)-1; i++ {
		for j := 1; j < len(grid)-1; j++ {
			if grid[i][j] != byte('@') {
				continue
			}
			rolls := bytes.Count(
				[]byte{
					// top
					grid[i-1][j],
					grid[i-1][j-1],
					grid[i-1][j+1],
					// middle
					grid[i][j-1],
					grid[i][j+1],
					// bottom
					grid[i+1][j],
					grid[i+1][j-1],
					grid[i+1][j+1],
				},
				[]byte("@"),
			)
			if rolls < 4 {
				removed++
			}
		}
	}

	return removed
}
