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

	tuples := GetOccurence(numbers)

	sortAsc(&tuples)
	fmt.Printf("tuples: %v\n", tuples)

}

// Analyze your list of IDs. What do you get if you multiply together the three IDs which appear most often?
// Read list -> parse numbers -> put into map -> sort top 3 most common -> multiply together

type Tuple struct {
	number int
	count  int
}

// [(5, 3), (17,2), (23, 1)]
func sortAsc(tuples *[]Tuple) {

	size := len(*tuples)

	arr := *tuples
	if len(arr) == 0 {
		return
	}

	for i := 1; i < size; i++ {
		key := arr[i]
		j := i - 1

		for j >= 0 && arr[j].count > key.count {
			arr[j+1] = arr[j]
			j = j - 1
		}
		arr[j+1] = key

	}
}

func FindElementIndex(tcount int, list *[]Tuple) int {

	if list == nil {
		return 0
	}

	s := *list
	if len(s) == 0 {
		return 0
	}

	for i, n := range s {
		if tcount > n.count {
			continue
		}
		if tcount <= n.count {
			return i
		}
	}
	return len(*list)
}

func AddElement(tuple Tuple, list *[]Tuple) {

	index := FindElementIndex(tuple.count, list)
	result := make([]Tuple, 0, len((*list))+1)

	result = append(result, (*list)[:index]...)
	result = append(result, tuple)
	result = append(result, (*list)[index:]...)

	*list = result
}

// Takes all numbers from input, parse values to a map to count occurences, then returns a list of tuples
func GetOccurence(numbers []int) []Tuple {

	nfreq := make(map[int]int, 0)

	values := []Tuple{}

	for _, n := range numbers {
		nfreq[n]++
	}
	for key, val := range nfreq {
		tuple := Tuple{number: key, count: val}
		values = append(values, tuple)
	}

	return values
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

/*
func GetNMostCommon(n int, tlist *[]Tuple) []int {

	commons := make([]int, 0, n)

	size := len(*tlist)

	if n <= 0 {
		return commons
	}

	if size <= 0 {
		return commons
	}

	if n >= size {
		commons = make([]int, size)
	}

	for i := size - 1; i > n; i-- {
		commons = append(commons, (*tlist)[i].number)
	}
	if n >= size {
		for _, t := range *tlist {
			commons = append(commons, t.number)
		}
		return commons
	}
} */
