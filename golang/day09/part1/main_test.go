package part1

import (
	"log"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPart1(t *testing.T) {
	f, err := os.Open("../input/small.txt")
	if err != nil {
		log.Fatal(err)
	}

	expected := 50
	actual := Solution(f)

	assert.Equal(t, expected, actual)
}
