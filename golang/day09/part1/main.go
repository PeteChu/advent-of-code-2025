package part1

import (
	"bufio"
	"io"
	"log"
	"strconv"
	"strings"
)

func Solution(reader io.Reader) int {
	scanner := bufio.NewScanner(reader)

	tiles := [][]int{}

	for scanner.Scan() {
		line := scanner.Text()
		n := strings.Split(line, ",")
		x, err := strconv.Atoi(n[0])
		if err != nil {
			log.Fatal(err)
		}
		y, err := strconv.Atoi(n[1])
		if err != nil {
			log.Fatal(err)
		}

		tiles = append(tiles, []int{x, y})
	}

	largestArea := 0
	for i := 0; i < len(tiles); i++ {
		for j := i + 1; j < len(tiles); j++ {
			l := abs(tiles[j][0]-tiles[i][0]) + 1
			w := abs(tiles[j][1]-tiles[i][1]) + 1
			largestArea = max(largestArea, l*w)
		}
	}
	return largestArea
}

func abs(n int) int {
	if n > 0 {
		return n
	}
	return n * -1
}
