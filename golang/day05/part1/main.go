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

	ranges := [][]int{}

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
		ranges = append(ranges, []int{start, end})
	}

	fresh := 0
	for scanner.Scan() {
		id, err := strconv.Atoi(scanner.Text())
		if err != nil {
			log.Fatal(err)
		}
		for _, r := range ranges {
			if id >= r[0] && id <= r[1] {
				fresh++
				break
			}
		}
	}

	return fresh
}
