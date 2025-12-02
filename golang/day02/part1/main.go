package part1

import (
	"log"
	"strconv"
	"strings"
)

func Solve(input string) int {
	iter := strings.SplitSeq(strings.TrimSpace(input), ",")
	sum := 0
	for r := range iter {
		ranges := strings.Split(r, "-")
		start, err := strconv.Atoi(ranges[0])
		if err != nil {
			log.Fatal(err)
		}
		end, err := strconv.Atoi(ranges[1])
		if err != nil {
			log.Fatal(err)
		}

		for start <= end {
			temp := strconv.Itoa(start)
			if temp[:len(temp)/2] == temp[len(temp)/2:] {
				sum += start
			}
			start++
		}
	}
	return sum
}
