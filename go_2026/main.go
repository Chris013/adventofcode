package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
)

type NumberCount struct {
	Number int
	Count  int
}

func main() {

	file, err := os.Open("input.txt")
	if err != nil {
		fmt.Println("Error reading file:", err)
		return
	}

	defer file.Close()

	counts := make(map[int]int)

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		num, err := strconv.Atoi(scanner.Text())
		if err != nil {
			continue
		}
		counts[num]++
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading file lines:", err)
	}

	var countSliceDesc []NumberCount
	for num, count := range counts {
		countSliceDesc = append(countSliceDesc, NumberCount{Number: num, Count: count})
	}

	slices.SortFunc(countSliceDesc, func(a, b NumberCount) int {
		return b.Count - a.Count
	})

	limit := 3
	if len(countSliceDesc) < limit {
		limit = len(countSliceDesc)
	}

	product := 1

	for i := 0; i < limit; i++ {
		product *= countSliceDesc[i].Number
	}

	fmt.Printf("The product of the counts of the top %d most frequent numbers is: %d\n", limit, product)

	var countSliceAsc []NumberCount
	for num, count := range counts {
		countSliceAsc = append(countSliceAsc, NumberCount{Number: num, Count: count})
	}

	slices.SortFunc(countSliceAsc, func(a, b NumberCount) int {
		return a.Count - b.Count
	})

	if len(countSliceAsc) < limit {
		limit = len(countSliceAsc)
	}

	product = 1

	for i := 0; i < limit; i++ {
		product *= countSliceAsc[i].Number
	}

	fmt.Printf("The product of the counts of the bottom %d least frequent numbers is: %d\n", limit, product)
}
