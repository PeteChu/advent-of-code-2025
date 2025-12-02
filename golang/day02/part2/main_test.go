package part2

import (
	"log"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPart2(t *testing.T) {
	b, err := os.ReadFile("../input/small.txt")
	if err != nil {
		log.Fatal(err)
	}

	expected := 4174379265
	actual := Solve(string(b))

	assert.Equal(t, expected, actual)
}
