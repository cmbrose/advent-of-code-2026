package main

import (
	"fmt"

	"main/util"
)

func waypointToPosition(waypoint rune) int {
	switch waypoint {
	case 'r': return 0
	case 'o': return 1
	case 'y': return 2
	case 'g': return 3
	case 'b': return 4
	case 'v': return 5
	}

	panic(fmt.Sprintf("Unknown waypoint %q", waypoint))
}

func waypointDistance(from, to rune) int {
	fromPosition := waypointToPosition(from)
	toPosition := waypointToPosition(to)

	distance := toPosition - fromPosition

	if distance > 0 {
		 return distance
	}
	if distance == 0 {
		return 6
	}
	return distance + 6
}

func main() {
	currentWaypoint := 'r'
	totalDistance := 0

	line := util.ReadInputLines()[0]
	for _, targetWaypoint := range line {
		totalDistance += waypointDistance(currentWaypoint, targetWaypoint)
		currentWaypoint = targetWaypoint
	}

	fmt.Printf("%d\n", totalDistance)
}

