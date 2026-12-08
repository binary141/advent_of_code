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

				count += checkRotation(row, col, i, maxSize, lines)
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

func checkRotation(row, col, i, maxSize int, lines []string) int {
	count := 0

	for t := range i {
		factor := t // int(math.Ceil(float64(i) / float64(2)))
		// fmt.Printf("Factor is %d\n", factor)

		if row+factor >= maxSize {
			continue
		}
		if col+i >= maxSize {
			continue
		}
		if col-factor < 0 {
			continue
		}
		if row+factor+i >= maxSize {
			continue
		}
		if col+i-factor >= maxSize {
			continue
		}

		if isSquare(lines[row+factor][col+i]) &&
			isSquare(lines[row+i][col-factor]) &&
			isSquare(lines[row+factor+i][col+i-factor]) {

			fmt.Printf("Checking %d/%d -> %v\n", row+factor, col+i, isSquare(lines[row+factor][col+i]))
			fmt.Printf("Checking %d/%d -> %v\n", row+i, col-factor, isSquare(lines[row+i][col-factor]))
			fmt.Printf("Checking %d/%d -> %v\n\n\n", row+factor+i, col+i-factor, isSquare(lines[row+factor+i][col+i-factor]))
			count++
		}
	}

	return count
}
