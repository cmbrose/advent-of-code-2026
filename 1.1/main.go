package main

import (
	"fmt"

	"main/util"
)

const TopN int = 3

type ValCntPair struct{val, cnt int}

func main() {
	cnts := make(map[int]int)
	top := make([]ValCntPair, TopN)

	for _, line := range util.ReadInputLines() {
		val := util.AssertInt(line)
		oldCnt := cnts[val]
		cnts[val] = oldCnt + 1

		top = tryNewMax(top, ValCntPair{val, oldCnt + 1})
	}

	topVals := util.Map(top, func(pair ValCntPair) int { return pair.val })

	fmt.Printf("%d\n", util.Product(topVals))
}

func tryNewMax(top []ValCntPair, test ValCntPair) []ValCntPair {
	i := 0
	for ; i < len(top); i += 1 {
		if top[i].val == test.val {
			top[i].cnt = test.cnt
			break
		}

		if top[i].cnt < test.cnt {
			// Pull the lower values down
			for j := len(top) - 1; j > i; j -= 1 {
				top[j] = top[j - 1]
			}

			top[i] = test
			break
		}
	}

	return top
}
