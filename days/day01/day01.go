package day01

import (
	"fmt"
	"github.com/MoustafaHaroun/Advent-of-Code/internal/util"
	"math"
	"sort"
	"strconv"
	"strings"
)

func Solve() {
	lines := util.ReadInput("./input/day01.txt")

	var result int
	lList, rList := buildLists(lines)

	sort.Ints(lList)
	sort.Ints(rList)

	for i := 0; i < len(rList); i++ {
		result += int(math.Abs(float64(lList[i] - rList[i])))
	}

	part2 := calSimilarityScore(lList, rList)

	fmt.Println("day 01 part 1 & 2 results: ", result, part2)
}

func calSimilarityScore(a []int, b []int) int {
	var result int

	var memo = make(map[int]int)

	for i := 0; i < len(a); i++ {
		target := a[i]

		_, ok := memo[target]

		if !ok {
			memo[target] = count(b, target)
		}

		result += target * memo[target]
	}

	return result
}

func count(list []int, target int) int {
	var counter int

	for i := 0; i < len(list); i++ {
		if list[i] == target {
			counter++
		}
	}

	return counter
}

func buildLists(lines []string) ([]int, []int) {
	var leftLines []int
	var rightLines []int

	for _, line := range lines {
		brokenLine := strings.Fields(line)

		a, err := strconv.Atoi(brokenLine[0])
		if err != nil {
			panic(err)
		}

		b, err := strconv.Atoi(brokenLine[1])
		if err != nil {
			panic(err)
		}

		leftLines = append(leftLines, a)
		rightLines = append(rightLines, b)
	}

	return leftLines, rightLines
}
