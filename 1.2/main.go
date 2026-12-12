package main

import (
	"fmt"
	"math"

	"main/util"
)

const BottomN int = 3

type ValCntPair struct{val, cnt int}

func main() {
	cnts := make(map[int]int)
	for _, line := range util.ReadInputLines() {
		val := util.AssertInt(line)
		oldCnt := cnts[val]
		cnts[val] = oldCnt + 1
	}

	bottom := make([]ValCntPair, BottomN)
	for i := 0; i < BottomN; i += 1 {
		bottom[i] = ValCntPair{-1, math.MaxInt}
	}
	for val, cnt := range cnts {
		bottom = tryNewBottom(bottom, ValCntPair{val, cnt})
	}

	bottomVals := util.Map(bottom, func(pair ValCntPair) int { return pair.val })

	fmt.Printf("%v => %d\n", bottomVals, util.Product(bottomVals))
}

func tryNewBottom(bottom []ValCntPair, test ValCntPair) []ValCntPair {
	for i := 0; i < len(bottom); i += 1 {
		if bottom[i].cnt >= test.cnt {
			// Pull the bigger values down
			for j := len(bottom) - 1; j > i; j -= 1 {
				bottom[j] = bottom[j - 1]
			}

			bottom[i] = test
			break
		}
	}

	return bottom
}
