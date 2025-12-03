package part2

import (
	"bufio"
	"io"
	"log"
	"strconv"
	"strings"
)

func Solution(reader io.Reader) int {
	scanner := bufio.NewScanner(reader)
	sum := 0
	for scanner.Scan() {
		line := scanner.Text()
		turnOff := len(line) - 12
		skips := make([]bool, len(line))
		for i := 1; i < len(line); i++ {
			pointerLeft := i - 1
			for turnOff > 0 && pointerLeft >= 0 {
				if !skips[pointerLeft] && line[pointerLeft] < line[i] {
					skips[pointerLeft] = true
					turnOff--
				}
				pointerLeft--
			}
		}
		var sb strings.Builder
		count := 0
		for i := range skips {
			if !skips[i] && count < 12 {
				sb.WriteByte(line[i])
				count++
			}
		}
		joltages, err := strconv.Atoi(sb.String())
		if err != nil {
			log.Fatal(err)
		}
		sum += joltages
		sb.Reset()
	}
	return sum
}
