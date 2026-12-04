package main

import (
	"bufio"
	"fmt"
	"log"
	"math"
	"os"
	"strconv"
)

type number struct {
	Count  int
	Number int
}

func main() {
	file, err := os.Open("./input.txt")
	if err != nil {
		log.Fatalf("opening input: %v", err)
	}

	defer file.Close()

	scanner := bufio.NewScanner(file)

	nums := make(map[int]int, 0)

	// Loop through each line
	for scanner.Scan() {
		line := scanner.Text()

		num, err := strconv.Atoi(line)
		if err != nil {
			log.Printf("line not a number: %s", line)
		}

		count, exists := nums[num]
		if !exists {
			nums[num] = 1
			continue
		}

		nums[num] = count + 1
	}

	// Check for any errors that occurred during scanning
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	var first, second, third number

	first.Count = math.MaxInt
	second.Count = math.MaxInt
	third.Count = math.MaxInt

	for num, count := range nums {
		if count < first.Count {
			third = second
			second = first
			first.Count = count
			first.Number = num
			continue
		}

		if count < second.Count {
			third = second
			second.Count = count
			second.Number = num
			continue
		}

		if count < third.Count {
			third.Count = count
			third.Number = num
			continue
		}

	}

	fmt.Println(first.Number * second.Number * third.Number)
}
