package part1

import (
	"log"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSolve(t *testing.T) {
	b, err := os.ReadFile("../input/small.txt")
	if err != nil {
		log.Fatal(err)
	}

	expected := -1
	actual := Solve(string(b))

	assert.Equal(t, expected, actual)
}
