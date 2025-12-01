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
		num, err := strconv.Atoi(turn[1:])
		if err != nil {
			log.Fatal(err.Error())
		}

		if turn[0] == 'L' {
			start += (num * -1)
		} else {
			start += num
		}

		if start > 99 {
			start %= 100
		} else if start < -99 {
			start %= -100
		}

		if start == 0 {
			count++
		}
	}
	return count
}
