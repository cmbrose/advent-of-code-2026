package main

import (
	"fmt"

	"main/util"
)

func main() {
	grid := util.ReadInputRuneGrid()
	totalSquares := 0

	for y := 0; y < len(grid) - 1; y += 1 {
		for x := 0; x < len(grid[y]) - 1; x += 1 {
			totalSquares += countSquaresFromPosition(x, y, grid)
		}
	}

	fmt.Printf("%d\n", totalSquares)
}

func countSquaresFromPosition(leftX, topY int, grid [][]rune) int {
	if grid[topY][leftX] != '#' {
		return 0
	}

	totalSquares := 0

	// Sweep to the right and find trees, then test the other 2 square positions on the implied Y positions
	for rightX := leftX + 1; rightX < len(grid[topY]); rightX += 1 {
		if grid[topY][rightX] != '#' {
			continue
		}

		distance := rightX - leftX
		bottomY := topY + distance

		if bottomY >= len(grid) {
			// No point trying the remaining X positions, they will just go furthur off the bottom
			break
		}

		if grid[bottomY][rightX] == '#' && grid[bottomY][leftX] == '#' {
			util.Debugf("Square at (%d, %d) to (%d, %d)\n", leftX, topY, rightX, bottomY)
			totalSquares += 1
		}
	}

	return totalSquares
}

