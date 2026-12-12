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

// Start from input position: x1,y1
// Pick a target position x2,y2 in in the lower-right (can be the same row)
// Get the delta (dx, dy) = (x2 - x1, y2 - y1). dx and dy must be > 0 by definition
// Other 2 positions are:
// - (x3, y3) = (x2 - dy, y2 + dx)
// - (x4, y4) = (x3 - dx, y3 - dy)
//
// Technically (x1, y1) = (x4 + dy, y4 - dx), but that is just sanity checks
func countSquaresFromPosition(x1, y1 int, grid [][]rune) int {
	if grid[y1][x1] != '#' {
		return 0
	}

	totalSquares := 0

	for y2 := y1; y2 < len(grid); y2 += 1 {
		dy := y2 - y1

		for x2 := x1 + 1; x2 < len(grid[y1]); x2 += 1 {
			if grid[y2][x2] != '#' {
				continue
			}

			dx := x2 - x1

			// if bottomY >= len(grid) {
			// 	// No point trying the remaining X positions, they will just go furthur off the bottom
			// 	break
			// }

			x3 := x2 - dy
			y3 := y2 + dx
			if x3 < 0 || y3 >= len(grid) || grid[y3][x3] != '#' {
				continue
			}

			x4 := x3 - dx
			y4 := y3 - dy
			if x4 < 0 || y4 < 0 || grid[y4][x4] != '#' {
				continue
			}

			testX1 := x4 + dy
			testY1 := y4 - dx
			if testX1 != x1 || testY1 != y1 {
				panic(fmt.Sprintf("Algo looks wrong: (%d, %d) to (%d, %d)", x1, y1, x2, y2))
			}

			util.Debugf("Square at (%d, %d) to (%d, %d) to (%d, %d) to (%d, %d)\n", x1, y1, x2, y2, x3, y3, x4, y4)
			totalSquares += 1
		}
	}

	return totalSquares
}

// #...#
// .....
// .....
// .....
// #...#
//
// 0,0 | 4,0 | 4,4 | 0,4
//     | 4,0 | 0,4 | -4,0

// .#...
// ....#
// .....
// #....
// ...#.
//
// 1,0 | 4,1 | 3,4  | 0,3
//       3,1 | -1,3 | -3,-1

// ....#..
// .......
// #......
// .......
// ......#
// .......
// ..#....
//
// 4,0 | 6,4 | 2,6 | 0,2    | 4,0
//     | 2,4 | -4,2 | -2,-4 | 4,-2
