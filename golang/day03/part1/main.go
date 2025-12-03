package part1

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"strconv"
)

func Solve(reader io.Reader) int {
	scanner := bufio.NewScanner(reader)

	sum := 0

	for scanner.Scan() {
		line := scanner.Text()

		m := 0

		for i := 0; i < len(line); i++ {
			for j := i + 1; j < len(line); j++ {
				t := fmt.Sprintf("%s%s", string(line[i]), string(line[j]))
				n, err := strconv.Atoi(t)
				if err != nil {
					log.Fatal(err)
				}
				if n > m {
					m = n
				}
			}
		}
		sum += m
	}
	return sum
}
