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
		log.Fatal(err.Error())
	}

	expect := 6
	got := Solve(string(b))

	assert.Equal(t, expect, got)
}
