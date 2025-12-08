package part2

import (
	"bufio"
	"io"
	"log"
	"slices"
	"strconv"
	"strings"
)

func Solution(reader io.Reader) int {
	scanner := bufio.NewScanner(reader)

	pairs := [][]int{}

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			break
		}
		r := strings.Split(line, "-")
		start, err := strconv.Atoi(r[0])
		if err != nil {
			log.Fatal(err)
		}
		end, err := strconv.Atoi(r[1])
		if err != nil {
			log.Fatal(err)
		}
		pairs = append(pairs, []int{start, end})
	}

	slices.SortFunc(pairs, func(a, b []int) int {
		return a[0] - b[0]
	})

	lastEnd := 0
	for i := range pairs {
		if pairs[i][0] <= lastEnd {
			pairs[i][0] = lastEnd + 1
		}
		lastEnd = pairs[i][1]
	}

	fresh := 0
	for _, r := range pairs {
		if r[0] > r[1] {
			continue
		}
		fresh += abs(r[0]-r[1]) + 1
	}
	return fresh
}

func abs(n int) int {
	if n > 0 {
		return n
	}
	return n * -1
}
