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

	for row := range lines {
		// we are on the last row, so we can't find any more squares since they have already been accounted for
		if row == maxSize {
			continue
		}

		for col := range maxSize {
			// we are at the end so we can't find any more squares
			if col == maxSize {
				continue
			}

			// current is not part of the square, so we can skip
			if !isSquare(lines[row][col]) {
				continue
			}

			fmt.Printf("Corner at %d/%d\n", row, col)

			// now find the squares from size 1 to size max
			for i := range maxSize {
				i = i + 1
				fmt.Printf("Size: %d\n", i)

				count += plainSquare(row, col, i, maxSize, lines)

				count += check45degree(row, col, i, maxSize, lines)
				// count += checkNegative45degree(row, col, i, maxSize, lines)

				// try to assume that we are a corner on +45 degrees (positive x slope, or rotated clockwise)
				// if (row+1 < maxSize) && isSquare(lines[row+1][col+i]) && // one row down
				// 	(col-1 > 0) && isSquare(lines[row+i][col-1]) && // one column to the left
				// 	(row+1+i < maxSize && col+i-1 < maxSize) && isSquare(lines[row+i+1][col+i-1]) { // opposite corner
				// 	count += 1
				// }

				// try to assume that we are a corner on -45 degrees (negative x slope, or rotated counter-clockwise)
				// if (row+1 < maxSize) && isSquare(lines[row+1][col+i]) && // one row down
				// 	(row+1+i < maxSize && col-1 > 0) && isSquare(lines[row+1+i][col-1]) && // one column to the left
				// 	(row+1+i < maxSize && col+i-1 < maxSize) && isSquare(lines[row+i+1][col+i-1]) { // opposite corner
				// 	count += 1
				// }

			}
		}
	}

	fmt.Println(count)
}

func plainSquare(row, col, i, maxSize int, lines []string) int {
	// bounds check
	if (row+i >= maxSize) || (col+i >= maxSize) {
		return 0
	}

	if isSquare(lines[row][col+i]) && // on the same row
		isSquare(lines[row+i][col]) && // same column
		isSquare(lines[row+i][col+i]) { // opposite corner
		return 1
	}
	return 0
}

func check45degree(row, col, i, maxSize int, lines []string) int {
	if row+1 >= maxSize {
		return 0
	}
	if col+i >= maxSize {
		return 0
	}
	if col-1 < 0 {
		return 0
	}
	if row+1+i >= maxSize {
		return 0
	}
	if col+i-1 >= maxSize {
		return 0
	}

	if isSquare(lines[row+1][col+i]) &&
		isSquare(lines[row+i][col-1]) &&
		isSquare(lines[row+1+i][col+i-1]) {

		fmt.Printf("Checking %d/%d -> %v\n", row+1, col+i, isSquare(lines[row+1][col+i]))
		fmt.Printf("Checking %d/%d -> %v\n", row+i, col-1, isSquare(lines[row+i][col-1]))
		fmt.Printf("Checking %d/%d -> %v\n\n\n", row+1+i, col+i-1, isSquare(lines[row+1+i][col+i-1]))
		return 1
	}

	return 0
}
