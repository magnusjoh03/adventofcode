package main

import (
	"fmt"
	"log"
	"os"
)

var waypoint = [...]rune{'r', 'o', 'y', 'g', 'b', 'v'}
var currentWaypoint int
var numberJumps int

func main() {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatalf("Could not open input file: %s", err)
	}
	input := string(data)
	for _, char := range input {
		if !isWaypoint(char) {
			continue
		}
		nextWaypoint(char)
	}
	fmt.Printf("Jumps: %d\n", numberJumps)

	// Step 2
	numberJumps = 0
	currentWaypoint = 0
	newInput := reorganiseInput(input)
	for _, char := range newInput {
		if !isWaypoint(char) {
			continue
		}
		nextWaypoint(char)
	}
	fmt.Printf("Jumps: %d\n", numberJumps)
}

// Count how many jumps to next waypoint
func nextWaypoint(nextLetter rune) {
	numberJumps++
	currentWaypoint = (currentWaypoint + 1) % len(waypoint)
	for waypoint[currentWaypoint] != nextLetter {
		numberJumps++
		currentWaypoint = (currentWaypoint + 1) % len(waypoint)
	}
}

func isWaypoint(r rune) bool {
	for _, w := range waypoint {
		if w == r {
			return true
		}
	}
	return false
}

// Step 2
func reorganiseInput(input string) string {
	counts := make(map[rune]int)
	for _, c := range input {
		counts[c]++
	}

	reOrganised := make([]rune, 0)
	for _, c := range "rvbgyo" {
		for i := 0; i < counts[c]; i++ {
			reOrganised = append(reOrganised, c)
		}
	}
	return string(reOrganised)
}

// 'r', 'v', 'b', 'g', 'y', 'o'
