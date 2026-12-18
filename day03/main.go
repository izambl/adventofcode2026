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

	tileMap2, err2 := utils.LoadTileMap("day03/input01.txt")
	if err2 != nil {
		fmt.Println("Error:", err2)
		return
	}

	// Part 01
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
					if ixRow+squareSize < len(tileMap) {
						if tileMap[ixRow+squareSize][ixTile] == '#' && tileMap[ixRow+squareSize][ixTile+squareSize] == '#' {
							squareCount += 1
							fmt.Printf("Found square of size %d at (%d, %d)\n", squareSize, ixRow, ixTile)
						}
					}
				}
			}
		}
	}

	// Part 02
	squareCount2 := 0
	for tly, row := range tileMap2 {
		for tlx, tile := range row {
			if tile != '#' {
				continue
			}
			// Search for squares
			for trx := tlx + 1; trx < len(row); trx++ {
				for try := tly; try < len(tileMap2); try++ {
					currentTile := tileMap2[try][trx]
					if currentTile != '#' {
						continue
					}

					distanceX := trx - tlx
					distanceY := try - tly

					drx := trx - distanceY
					dry := try + distanceX

					dlx := drx - distanceX
					dly := dry - distanceY

					if dlx < 0 || dly < 0 || drx >= len(row) || dry >= len(tileMap2) {
						continue
					}

					if tileMap2[dry][drx] == '#' && tileMap2[dly][dlx] == '#' {
						squareCount2 += 1
						fmt.Printf("Found square at (%d, %d) (%d, %d) (%d, %d) (%d, %d)\n", tlx, tly, trx, try, drx, dry, dlx, dly)
					}
				}
			}
		}
	}

	fmt.Printf("Part 1: %d\n", squareCount)
	fmt.Printf("Part 2: %v\n", squareCount2)
}
