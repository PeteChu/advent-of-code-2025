package part2

import (
	"log"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPart2(t *testing.T) {
	f, err := os.Open("../input/full.txt")
	if err != nil {
		log.Fatal(err)
	}

	expected := 3_121_910_778_619
	actual := Solution(f)

	assert.Equal(t, expected, actual)
}
