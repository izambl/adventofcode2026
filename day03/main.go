package main

import (
	"adventofcode2026/utils"
	"fmt"
)


func main() {
	tileMap, err := utils.LoadTileMap("day03/input01.txt")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	
	squareCount := 0
	for ixRow, row := range tileMap {
		for ixTile, tile := range row {
			if tile != '#' {
				continue
			}
			// Search for squares
			for i := ixTile + 1; i < len(row); i++ {
				if row[i] == '#' {
					squareSize := i - ixTile
					if ixRow + squareSize < len(tileMap) {
						if tileMap[ixRow + squareSize][ixTile] == '#' && tileMap[ixRow + squareSize][ixTile + squareSize] == '#' {
							squareCount += 1
							fmt.Printf("Found square of size %d at (%d, %d)\n", squareSize, ixRow, ixTile)
						}
					}
				}
			}
		}
	}

	fmt.Printf("Part 1: %d\n", squareCount)
	fmt.Printf("Part 2: %v\n", 2)
}
