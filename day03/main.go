package main

import (
	"adventofcode2026/utils"
	"fmt"
)


func main() {
	tileMap, err := utils.LoadTileMap("day03/inputTest.txt")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	
	utils.PrintTileMap(tileMap)

	fmt.Printf("Part 1: %d\n", 1)
	fmt.Printf("Part 2: %v\n", 2)
}
