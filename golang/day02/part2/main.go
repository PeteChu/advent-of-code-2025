package part2

import (
	"log"
	"strconv"
	"strings"
)

func ParseInput(input string) (int, int, error) {
	ranges := strings.Split(input, "-")
	start, err := strconv.Atoi(ranges[0])
	if err != nil {
		return 0, 0, nil
	}
	end, err := strconv.Atoi(ranges[1])
	if err != nil {
		return 0, 0, nil
	}
	return start, end, nil
}

func Solve(input string) int {
	iter := strings.SplitSeq(strings.TrimSpace(input), ",")
	sum := 0
	for ranges := range iter {
		start, end, err := ParseInput(ranges)
		if err != nil {
			log.Fatal(err)
		}

		for start <= end {
			seq := strconv.Itoa(start)
			for i := 0; i <= len(seq)/2; i++ {
				sub := seq[:len(seq)/2-i]
				found := strings.Count(seq, sub)
				if len(sub)*found == len(seq) {
					sum += start
					break
				}
			}
			start++
		}
	}
	return sum
}
