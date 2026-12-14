// Package utils contains shared helpers for Advent of Code solutions.
package utils

import (
	"fmt"
	"os"
	"strings"
)

type TileMap [][]byte

func LoadFile(filePath string) ([]string, error) {
	contents, err := os.ReadFile(filePath)

	if err != nil {
		fmt.Println("File reading error", err)
		return nil, err
	}

	return strings.Split(string(contents), "\n"), nil
}

func LoadTileMap(filePath string) (TileMap, error) {
	lines, err := LoadFile(filePath)
	if err != nil {
		return nil, err
	}

	tileMap := make(TileMap, len(lines))
	for i, line := range lines {
		tileMap[i] = []byte(line)
	}

	return tileMap, nil
}

func PrintTileMap(tileMap TileMap) {
	for _, row := range tileMap {
		fmt.Println(string(row))
	}
}	