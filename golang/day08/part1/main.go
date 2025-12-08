package part1

import (
	"bufio"
	"io"
	"log"
	"math"
	"slices"
	"sort"
	"strconv"
	"strings"
)

type DSU struct {
	parent []int
	size   []int
}

func NewDSU(n int) *DSU {
	parent := make([]int, n)
	size := make([]int, n)

	for i := range n {
		parent[i] = i
		size[i] = 1
	}
	return &DSU{parent, size}
}

func (d *DSU) find(x int) int {
	if d.parent[x] != x {
		d.parent[x] = d.find(d.parent[x])
	}
	return d.parent[x]
}

func (d *DSU) union(x, y int) bool {
	rootX := d.find(x)
	rootY := d.find(y)

	if rootX == rootY {
		return false
	}

	if d.size[rootX] < d.size[rootY] {
		rootX, rootY = rootY, rootX
	}
	d.parent[rootY] = rootX
	d.size[rootX] += d.size[rootY]
	return true
}

type Position struct {
	X, Y, Z int
}

type Edge struct {
	Dist float64
	I, J int
}

func Solution(reader io.Reader) int {
	scanner := bufio.NewScanner(reader)

	vertices := []Position{}

	for scanner.Scan() {
		v := scanner.Text()
		line := strings.Split(v, ",")

		x, err := strconv.Atoi(line[0])
		if err != nil {
			log.Fatal(err)
		}
		y, err := strconv.Atoi(line[1])
		if err != nil {
			log.Fatal(err)
		}
		z, err := strconv.Atoi(line[2])
		if err != nil {
			log.Fatal(err)
		}
		vertices = append(vertices, Position{x, y, z})
	}

	n := len(vertices)

	edges := make([]Edge, 0, n*(n-1)/2)

	for i := 0; i < len(vertices); i++ {
		for j := i + 1; j < len(vertices); j++ {
			if i == j {
				continue
			}
			dx := vertices[i].X - vertices[j].X
			dy := vertices[i].Y - vertices[j].Y
			dz := vertices[i].Z - vertices[j].Z
			distSquared := dx*dx + dy*dy + dz*dz
			edges = append(edges, Edge{
				Dist: math.Sqrt(float64(distSquared)),
				I:    i,
				J:    j,
			})
		}
	}

	sort.Slice(edges, func(i, j int) bool {
		return edges[i].Dist < edges[j].Dist
	})

	dsu := NewDSU(n)
	for i := range 1000 {
		if edges[i].I == edges[i].J {
			continue
		}
		dsu.union(edges[i].I, edges[i].J)
	}

	largestCircuits := slices.Clone(dsu.size)
	slices.SortFunc(largestCircuits, func(a, b int) int {
		return b - a
	})

	s := 1
	for _, i := range largestCircuits[:3] {
		s *= i
	}
	return s
}
