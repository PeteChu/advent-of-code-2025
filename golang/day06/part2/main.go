package part2

import (
	"bufio"
	"io"
	"log"
	"strconv"
	"strings"
)

func transpose(m [][]string) (matrix [][]string) {
	for i := 0; i < len(m[0]); i++ {
		t := make([]string, 0, len(m[0]))
		for j := range m {
			t = append(t, m[j][i])
		}
		matrix = append(matrix, t)
	}
	return matrix
}

func operate(operator string, a, b int) int {
	if operator == "+" {
		return a + b
	}
	return a * b
}

func Solution(reader io.Reader) int {
	scanner := bufio.NewScanner(reader)

	table := [][]string{}

	for scanner.Scan() {
		line := scanner.Text()
		table = append(table, strings.Split(line, ""))
	}

	sum := 0
	temp := 0
	op := ""
	for _, t := range transpose(table) {
		n := strings.TrimSpace(strings.Join(t, "")[:len(t)-1])
		if n == "" {
			sum += temp
			temp = 0
			continue
		}

		num, err := strconv.Atoi(n)
		if err != nil {
			log.Fatal(err)
		}

		if t[len(t)-1] == "*" || t[len(t)-1] == "+" {
			op = t[len(t)-1]
			temp = num
		} else {
			temp = operate(op, temp, num)
		}
	}

	return sum + temp
}
