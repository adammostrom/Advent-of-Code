package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

func main() {
	numbers := readInput("input_example.txt")
	fmt.Printf("numbers: %v\n", numbers)
}

// Analyze your list of IDs. What do you get if you multiply together the three IDs which appear most often?
// Read list -> parse numbers -> put into map -> sort top 3 most common -> multiply together

type Tuple struct {
	number int
	count  int
}

func FindLargest(numbers []int) []int {

	nfreq := make(map[int]int, 0)

	for _, n := range numbers {
		nfreq[n]++
	}

	var sorted []Tuple

	for key, val := range nfreq {
		sorted = append(sorted, Tuple{number: key, count: val})
	}
}

// Read integers from input file
func readInput(filename string) []int {

	file, err := os.Open(filename)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	var numbers []int

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		n, err := strconv.Atoi(scanner.Text())
		if err != nil {
			fmt.Printf("invalid integer: %q\n", scanner.Text())
			continue
		}
		numbers = append(numbers, n)
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}
	return numbers
}
