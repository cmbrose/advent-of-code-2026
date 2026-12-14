package main

import (
	"math"
	"strings"

	"main/util"
)

type Set map[int]any

func (s Set) Add(v int)      { s[v] = nil }
func (s Set) Remove(v int)   { delete(s, v) }
func (s Set) Has(v int) bool { _, ok := s[v]; return ok }

type Graph map[int]Set

func (g Graph) AddConnection(n1, n2 int) {
	var s1, s2 Set

	if s1 = g[n1]; s1 == nil {
		s1 = make(Set)
		g[n1] = s1
	}
	s1.Add(n2)

	if s2 = g[n2]; s2 == nil {
		s2 = make(Set)
		g[n2] = s2
	}
	s2.Add(n1)
}

func (g Graph) RemoveEdges() {
	toRemove := util.Filter(util.Keys(g), func(n int) bool { return len(g[n]) < 4 })

	for _, n := range toRemove {
		// Edge or corner, delete it
		cs := g[n]
		delete(g, n)
		for n2 := range cs {
			g[n2].Remove(n)
		}
	}
}

func main() {
	graph := make(Graph)

	for _, line := range util.ReadInputLines() {
		pair := strings.Split(line, "-")
		n1 := util.AssertInt(pair[0])

		connections := strings.SplitSeq(pair[1], ",")
		for c := range connections {
			n2 := util.AssertInt(c)
			graph.AddConnection(n1, n2)
		}
	}

	dim := int(math.Sqrt(float64(len(graph))))
	grid := util.Grid[int](dim, dim)

	// Find the first corner
	for n, cs := range graph {
		if len(cs) <= 2 {
			grid[0][0] = n
			break
		}
	}

	// Find the first adj
	grid[1][0] = util.Keys(graph[grid[0][0]])[0]

	prev := grid[0][0]
	depth := 0
	for {
		x, y := depth+1, depth
		dx, dy := 1, 0

		for {
			for n := range graph[grid[x][y]] {
				found := false
				corner := false
				if n != prev && len(graph[n]) == 3 {
					found = true
				}
				if n != prev && len(graph[n]) == 2 {
					found = true
					corner = true
				}

				if found {
					prev = grid[x][y]
					x += dx
					y += dy
					grid[x][y] = n

					if corner {
						// 1,0 => 0,1 => -1,0 => 0,-1
						dx, dy = -dy, dx
					}

					break
				}
			}

			if x == depth && y == depth {
				break
			}
		}

		// First corner of the next ring - go one to the right of the current corder and find the adjacent cell with 4 connection
		nextCorner := util.Filter(util.Keys(graph[grid[depth+1][depth]]), func(n int) bool {
			return len(graph[n]) == 4
		})[0]
		grid[depth+1][depth+1] = nextCorner

		// Hack - the adjAdj barfs on the last (center) cell since it has nothing adjacent, but we just set it so bail out now
		if len(graph) == 9 {
			break
		}

		// Next cell from the next corner - go two to the right of the current corner and find the adjacent cell with 4 connection
		nextCornerAdj := util.Filter(util.Keys(graph[grid[depth+2][depth]]), func(n int) bool {
			return len(graph[n]) == 4
		})[0]
		grid[depth+2][depth+1] = nextCornerAdj

		prev = nextCorner

		graph.RemoveEdges()
		depth += 1
	}

	util.PrintGrid(grid, " %4d")

	// TODO: from here I manually calculated the position of 2026 based on the grid output. Need to get it into code...
}
