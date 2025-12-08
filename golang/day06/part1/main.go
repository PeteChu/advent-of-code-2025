package part1

import (
	"bufio"
	"io"
	"log"
	"strconv"
	"strings"
)

func operate(operator string, a, b int) int {
	if operator == "+" {
		return a + b
	}
	return a * b
}

func Solution(reader io.Reader) int {
	scanner := bufio.NewScanner(reader)

	mathTable := [][]string{}

	for scanner.Scan() {
		line := scanner.Text()
		mathTable = append(mathTable, strings.Fields(line))
	}

	sum := 0

	for i := 0; i < len(mathTable[0]); i++ {
		op := mathTable[len(mathTable)-1][i]
		s := 0
		for j := 0; j < len(mathTable)-1; j++ {
			num, err := strconv.Atoi(mathTable[j][i])
			if err != nil {
				log.Fatal(err)
			}

			if j == 0 {
				s = num
				continue
			}
			s = operate(op, s, num)
		}
		sum += s
	}
	return sum
}
