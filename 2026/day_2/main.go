package main

import (
	"bufio"
	"fmt"
	"log"
	"math"
	"os"
	"slices"
	"strings"
)

type baseStr struct {
	str   string
	index int
}

func (b *baseStr) set() {
	b.str = "roygbv"
	b.index = 1
}

func (b *baseStr) distance(from, to string) float64 {
	if from == to {
		return float64(len(b.str) - 1)
	}

	fromIdx, toIdx := 0, 0

	for i, x := range b.str {
		if string(x) == from {
			fromIdx = i
		}

		if string(x) == to {
			toIdx = i
		}
	}

	if fromIdx < toIdx {
		return math.Abs(float64(fromIdx - toIdx))
	}

	return float64(len(b.str)-1) - math.Abs(float64(fromIdx-toIdx))

}

func (b *baseStr) getFurthest(lastChar string, blacklist []string) string {
	maxDist := float64(0)
	highestChar := ""

	for _, x := range b.str {
		ch := string(x)
		// can't use this one
		if slices.Contains(blacklist, ch) {
			continue
		}

		dist := b.distance(lastChar, ch)

		if dist > float64(maxDist) {
			maxDist = dist
			highestChar = ch
		}
	}

	if highestChar == "" {
		panic("None found")
	}

	return highestChar
}

func (b *baseStr) count() int {
	return b.index - 1
}

func (b *baseStr) next() string {
	s := b.str[b.index%len(b.str)]

	b.index += 1

	return string(s)
}

func main() {
	file, err := os.Open("./input.txt")
	if err != nil {
		log.Fatalf("opening input: %v", err)
	}

	defer file.Close()

	var prog baseStr

	prog.set()

	instructions := ""
	var rewritten strings.Builder
	instructionChars := map[string]int{
		"r": 0,
		"o": 0,
		"y": 0,
		"g": 0,
		"b": 0,
		"v": 0,
	}

	scanner := bufio.NewScanner(file)

	// Loop through each line
	for scanner.Scan() {
		instructions = scanner.Text()
	}

	// Check for any errors that occurred during scanning
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	for i := range instructions {
		c := string(instructions[i])
		v, ok := instructionChars[c]
		if !ok {
			instructionChars[c] = 1
		}

		instructionChars[c] = v + 1
	}

	for i := range instructions {
		blacklist := []string{}
		for k, v := range instructionChars {
			if v == 0 {
				blacklist = append(blacklist, k)
			}
		}

		from := "r"

		// we will always start on the first character of the instructions
		if i >= 1 {
			from = string(rewritten.String()[i-1])
		}

		ch := prog.getFurthest(from, blacklist)
		instructionChars[ch] = instructionChars[ch] - 1

		rewritten.WriteString(ch)
	}

	instructions = rewritten.String()

	for i := range instructions {
		c := string(instructions[i])

		for prog.next() != c {
			continue
		}

	}

	fmt.Println(prog.count())
}
