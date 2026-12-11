// Package utils contains shared helpers for Advent of Code solutions.
package utils

import (
	"fmt"
	"os"
	"strings"
)

func LoadFile(name string) ([]string, error) {
	contents, err := os.ReadFile(name)

	if err != nil {
		fmt.Println("File reading error", err)
		return nil, err
	}

	return strings.Split(string(contents), "\n"), nil
}