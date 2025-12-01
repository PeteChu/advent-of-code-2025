package part1

import (
	"log"
	"strconv"
	"strings"
)

func Solve(input string) int {
	start := 50
	count := 0

	for turn := range strings.FieldsSeq(input) {
		steps, err := strconv.Atoi(turn[1:])
		if err != nil {
			log.Fatal(err.Error())
		}

		if turn[0] == 'L' {
			for steps > 0 {
				start -= 1
				if start == 100 || start == -100 {
					start = 0
				}
				if start == 0 {
					count++
				}
				steps--
			}
		} else {
			for steps > 0 {
				start += 1
				if start == 100 || start == -100 {
					start = 0
				}
				if start == 0 {
					count++
				}
				steps--
			}
		}
	}
	return count
}
