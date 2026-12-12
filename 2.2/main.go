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
	line := util.ReadInputLines()[0]
	remainingUses := make(map[rune]int)
	for _, waypoint := range line {
		remainingUses[waypoint] += 1
	}

	fmt.Printf("%d\n", dumbWay(remainingUses))

	currentWaypoint := 'r'
	totalDistance := 0
	for {
		for remainingUses[currentWaypoint] > 0 {
			totalDistance += 6
			remainingUses[currentWaypoint] -= 1
		}
		delete(remainingUses, currentWaypoint)
		if len(remainingUses) == 0 {
			break
		}
		
		maxDistance := -1
		bestNextWaypoint := ' '
		for testWaypoint, _ := range remainingUses {
			dist := waypointDistance(currentWaypoint, testWaypoint)
			if dist > maxDistance {
				maxDistance = dist
				bestNextWaypoint = testWaypoint
			}
		}

		totalDistance += maxDistance
		remainingUses[bestNextWaypoint] -= 1
		currentWaypoint = bestNextWaypoint
	}

	fmt.Printf("%d\n", totalDistance)
}

func dumbWay(cnts map[rune]int) int {
	// Easy way is just r -> v -> b -> g -> o (in reverse, and there is no y in my input)

	totalDistance := 0
	totalDistance += 6 * cnts['r']
	totalDistance += 6 * (cnts['v'] - 1) + 5
	totalDistance += 6 * (cnts['b'] - 1) + 5
	totalDistance += 6 * (cnts['g'] - 1) + 5
	totalDistance += 6 * (cnts['o'] - 1) + 4

	return totalDistance
}
