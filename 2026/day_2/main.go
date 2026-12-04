package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

type baseStr struct {
	str   string
	index int
}

func (b *baseStr) set(s string) {
	b.str = s
	b.index = 1
}

func (b *baseStr) count() int {
	return b.index
}

func (b *baseStr) next() string {
	s := b.str[b.index%len(b.str)]

	b.index += 1

	fmt.Println(string(s))

	return string(s)
}

func main() {
	file, err := os.Open("./input.txt")
	if err != nil {
		log.Fatalf("opening input: %v", err)
	}

	defer file.Close()

	var prog baseStr

	prog.set("roygbv")

	instructions := ""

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

		for {
			if prog.next() == c {
				break
			}
		}

	}

	fmt.Println(prog.count() - 1)
}
