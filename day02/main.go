package main

import (
	"adventofcode2026/utils"
	"fmt"
	"strings"
)

type IdCount struct {
	num string
	count int
}

func main() {
	instruction, err := utils.LoadFile("day02/input01.txt")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	
  // Part 01

	currentPos := 0
	relativePos := 0
	txtMap := map[string]int{
		"r": 0,
		"o": 1,
		"y": 2,
		"g": 3,
		"b": 4,
		"v": 5,
	}

	for waypoint := range strings.SplitSeq(instruction[0], "")  {
		targetPos := txtMap[waypoint]		
		if targetPos > relativePos {
			currentPos += targetPos - relativePos
		} else {
			currentPos += (6 - relativePos) + targetPos
		}
		relativePos = targetPos
	}

	// Part 02

	waypointCount := map[string]int{}
	for wp := range strings.SplitSeq(instruction[0], "")  {
		waypointCount[wp]++
	}

	// Rearrange new instruction to maximize steps
	newInstruction := []string{}
	for _, wp := range []string{"r", "v", "b", "g", "y", "o" } { 
		if waypointCount[wp] > 0 {
			for i := 0; i < waypointCount[wp]; i++ {
				newInstruction = append(newInstruction, wp)
			}
		}
	}
	
	currentPos2 := 0
	relativePos2 := 0

	for _, waypoint := range newInstruction  {
		targetPos := txtMap[waypoint]		
		if targetPos > relativePos2 {
			currentPos2 += targetPos - relativePos2
		} else {
			currentPos2 += (6 - relativePos2) + targetPos
		}
		relativePos2 = targetPos
	}

	fmt.Printf("Part 1: %d\n", currentPos)
	fmt.Printf("Part 2: %v\n", currentPos2)
}
