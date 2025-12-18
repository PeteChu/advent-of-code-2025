package part2

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"strconv"
	"strings"
)

type Point struct {
	X, Y int
}

func Solution(reader io.Reader) int {
	tiles := []Point{}
	i, j := 0, 0
	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		line := strings.Split(scanner.Text(), ",")
		x, err := strconv.Atoi(line[0])
		if err != nil {
			log.Fatal(err)
		}
		y, err := strconv.Atoi(line[1])
		if err != nil {
			log.Fatal(err)
		}
		i, j = max(i, y), max(j, x)
		tiles = append(tiles, Point{x, y})
	}

	area := make([][]int, 0, i)
	for range i {
		area = append(area, make([]int, j))
	}

	for _, tile := range tiles {
		area[tile.Y-1][tile.X-1] = 1
	}

	for i := 0; i < len(area); i++ {
		for j := 0; j < len(area[0]); j++ {
			fmt.Print(area[i][j])
		}
		fmt.Println()
	}

	return 0
}
