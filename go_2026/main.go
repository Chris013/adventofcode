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

	dayThree()

}

func dayThree() {

	file, err := os.Open("./input-day3.txt")
	if err != nil {
		fmt.Println("Error reading file:", err)
		return
	}
	defer file.Close()

	// Initialize 2D slice
	var matrix [][]rune

	// Read file line by line
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lineText := scanner.Text()

		// Convert string into slice of runes
		row := []rune(lineText)

		// Append the row to our 2D matrix
		matrix = append(matrix, row)
	}

	// Check for any errors during scanning
	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading file lines:", err)
		return
	}

	targetChar := '#'

	maxPossibleStep := len(matrix)

	if len(matrix) > 0 && len(matrix[0]) < maxPossibleStep {
		maxPossibleStep = len(matrix[0])
	}

	squareCount := 0

	for step := 1; step < maxPossibleStep; step++ {
		squareCount += countSquares(matrix, step, targetChar)
	}

	fmt.Println("Total count of squares:", squareCount)
}

func countSquares(matrix [][]rune, step int, targetChar rune) int {
	count := 0
	rows := len(matrix) - step
	cols := len(matrix[0]) - step

	for row := 0; row < rows; row++ {
		for column := 0; column < cols; column++ {

			topLeftCorner := matrix[row][column]
			topRightCorner := matrix[row][column+step]
			bottomLeftCorner := matrix[row+step][column]
			bottomRightCorner := matrix[row+step][column+step]

			if topLeftCorner == targetChar && topRightCorner == targetChar && bottomLeftCorner == targetChar && bottomRightCorner == targetChar {
				count++
			}
		}
	}

	return count
}

func dayTwo() {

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
