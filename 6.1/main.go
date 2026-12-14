package main

import (
	"fmt"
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

func main() {
	graph := make(Graph)

	for _, line := range util.ReadInputLines() {
		pair := strings.Split(line, "-")
		n1 := util.AssertInt(pair[0])

		connections := strings.Split(pair[1], ",")
		for _, c := range connections {
			n2 := util.AssertInt(c)
			graph.AddConnection(n1, n2)
		}
	}

	for n, cs := range graph {
		util.Debugf("%d => %d\n", n, len(cs))
	}

	// Iteratively remove the corners and edges until only the center remains
	for len(graph) > 1 {
		toRemove := util.Filter(util.Keys(graph), func(n int) bool { return len(graph[n]) < 4 })

		for _, n := range toRemove {
			// Edge or corner, delete it
			cs := graph[n]
			delete(graph, n)
			for n2 := range cs {
				graph[n2].Remove(n)
			}
		}
	}

	center := util.Keys(graph)[0]

	fmt.Printf("%d\n", center)
}
