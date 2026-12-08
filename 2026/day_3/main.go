package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

func isSquare(s byte) bool {
	return string(s) == "#"
}

func main() {
	file, err := os.Open("./input.txt")
	if err != nil {
		log.Fatalf("opening input: %v", err)
	}

	defer file.Close()

	scanner := bufio.NewScanner(file)

	lines := []string{}

	// Loop through each line
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	maxSize := len(lines[0])

	count := 0

	// Check for any errors that occurred during scanning
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	// row
	for x, row := range lines {
		// we are on the last row, so we can't find any more squares since they have already been accounted for
		if x == maxSize {
			continue
		}

		// col
		for y := range row {
			// we are at the end so we can't find any more squares
			if y == maxSize {
				continue
			}

			// current is not part of the square, so we can skip
			if !isSquare(row[y]) {
				continue
			}

			// now find the squares from size 1 to size max
			for i := range maxSize {
				i = i + 1

				// bounds check
				if (x+i >= maxSize) || (y+i >= maxSize) {
					continue
				}

				if isSquare(row[y+i]) && // on the same row
					isSquare(lines[x+i][y]) && // same column
					isSquare(lines[x+i][y+i]) { // opposite corner
					count += 1
				}

			}
		}
	}

	fmt.Println(count)
}
