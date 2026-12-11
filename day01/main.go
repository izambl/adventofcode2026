package main

import (
	"adventofcode2026/utils"
	"fmt"
	"slices"
	"strconv"
)

type IdCount struct {
	num string
	count int
}

func main() {
	file, err := utils.LoadFile("day01/input01.txt")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	idsCountMap := map[string]int{}
	for _, id := range file {
		idsCountMap[id]++
	}

	idsCount := []IdCount{}

	for id, count := range idsCountMap {
		idsCount = append(idsCount, IdCount{num: id, count: count})
	}

	slices.SortFunc(idsCount, func(a, b IdCount) int {
		return b.count - a.count
	})

	a, _ := strconv.Atoi(idsCount[0].num)
	b, _ := strconv.Atoi(idsCount[1].num)
	c, _ := strconv.Atoi(idsCount[2].num)
	result01 := a * b * c

	x, _ := strconv.Atoi(idsCount[len(idsCount)-1].num)
	y, _ := strconv.Atoi(idsCount[len(idsCount)-2].num)
	z, _ := strconv.Atoi(idsCount[len(idsCount)-3].num)
	result02 := x * y * z


	fmt.Println("Result:", result01, result02)
}
