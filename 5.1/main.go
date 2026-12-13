package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"main/util"
)

type ButtonFunction struct {
	f   func(int) int
	rep string
}

func main() {
	line := util.ReadInputLines()[0]

	funcReps := strings.Fields(line)
	funcs := util.Map(funcReps, parseButtonFunction)

	countPossibleNumbers(0, funcs, 0, "")
	countPossibleNumbers(0, funcs, 1, "")
	countPossibleNumbers(0, funcs, 2, "")
	countPossibleNumbers(0, funcs, 3, "")

	possibleValues := util.Map(
		util.Filter(util.Keys(seen), func(k cacheEntry) bool {
			return k.remainingOps == 0
		}), func(k cacheEntry) int {
			return k.current
		})

	slices.Sort(possibleValues)
	util.Debugf("%v\n", possibleValues)

	fmt.Printf("%d\n", util.Sum(possibleValues))
}

type cacheEntry struct {
	current      int
	remainingOps int
}

var seen = make(map[cacheEntry]any)

func countPossibleNumbers(current int, funcs []ButtonFunction, remainingOps int, funcStack string) {
	key := cacheEntry{current, remainingOps}
	if _, ok := seen[key]; ok {
		util.Debugf("%d => %s (cached)\n", current, funcStack)
		return
	}
	seen[key] = nil

	if remainingOps == 0 {
		util.Debugf("%d => %s\n", current, funcStack)
		return
	}

	for _, f := range funcs {
		next := f.f(current)
		countPossibleNumbers(next, funcs, remainingOps-1, fmt.Sprintf("%s [%s]", funcStack, f.rep))
	}
}

func parseButtonFunction(rep string) ButtonFunction {
	rep = rep[1 : len(rep)-1]

	if rep == "oct" {
		util.Debugf("Added oct func\n")
		return ButtonFunction{
			func(val int) int {
				oct := 0
				pow := 1
				for val > 0 {
					oct += (val % 8) * pow
					val /= 8
					pow *= 10
				}
				return oct
			},
			rep,
		}
	}

	if rep == "bksp" {
		util.Debugf("Added bksp func\n")
		return ButtonFunction{
			func(val int) int {
				return val / 10
			},
			rep,
		}
	}

	if rep[0] == '*' {
		mult := util.AssertInt(rep[1:])
		util.Debugf("Added *%d func\n", mult)
		return ButtonFunction{
			func(val int) int {
				return val * mult
			},
			rep,
		}
	}

	if rep[0] == '/' {
		div := util.AssertInt(rep[1:])
		util.Debugf("Added /%d func\n", div)
		return ButtonFunction{
			func(val int) int {
				return val / div
			},
			rep,
		}
	}

	if strings.Contains(rep, "->") {
		pair := strings.Split(rep, "->")
		util.Debugf("Added %s->%s func\n", pair[0], pair[1])
		return ButtonFunction{
			func(val int) int {
				s := strconv.Itoa(val)
				s = strings.ReplaceAll(s, pair[0], pair[1])
				return util.AssertInt(s)
			},
			rep,
		}
	}

	digit := util.AssertInt(rep)
	util.Debugf("Added %d func\n", digit)
	return ButtonFunction{
		func(val int) int {
			return val*10 + digit
		},
		rep,
	}
}
