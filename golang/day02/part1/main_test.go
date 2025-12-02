package part1

import (
	"log"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPart1(t *testing.T) {
	b, err := os.ReadFile("../input/full.txt")
	if err != nil {
		log.Fatal(err)
	}

	expected := 1227775554
	actual := Solve(string(b))

	assert.Equal(t, expected, actual)
}
