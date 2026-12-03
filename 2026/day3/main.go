package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatalf("Could not open input file: %s", err)
	}
	defer file.Close()

	var grid []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		grid = append(grid, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		log.Fatalf("Could not read input file: %s", err)
	}
	fmt.Printf("Result: %d\n", countSquaresPart1(grid))
}

func countSquaresPart1(grid []string) int {
	length := len(grid)
	result := 0
	for r := 0; r < length; r++ {
		w := len(grid[r])
		for c := 0; c < w; c++ {
			if grid[r][c] != '#' {
				continue
			}
			for d := 1; r+d < length && c+d < w; d++ {
				if grid[r][c+d] == '#' && grid[r+d][c] == '#' && grid[r+d][c+d] == '#' {
					result++
				}
			}
		}
	}
	return result
}
