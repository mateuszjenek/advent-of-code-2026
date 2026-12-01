package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"slices"
	"strconv"
)

const groupSize = 3

type frequencyResult struct {
	mostCommonIDs, leastCommonIDs []int
}

func main() {
	path := flag.String("i", "testdata/puzzle_product_ids.txt", "input file path")
	flag.Parse()

	input, err := os.Open(*path)
	if err != nil {
		log.Fatal(err)
	}
	defer input.Close()

	answer, err := solve(input)
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("Most Common Products: %v", answer.mostCommonIDs)
	log.Printf("Most Common Products Ids Multiplied: %d", mul(answer.mostCommonIDs))
	log.Printf("Least Common Products: %v", answer.leastCommonIDs)
	log.Printf("Least Common Products Ids Multiplied: %d", mul(answer.leastCommonIDs))
}

func solve(input io.Reader) (frequencyResult, error) {
	counts := make(map[int]int)
	var mostCommonIDs []int

	scanner := bufio.NewScanner(input)
	for line := 1; scanner.Scan(); line++ {
		id, err := strconv.Atoi(scanner.Text())
		if err != nil {
			return frequencyResult{}, fmt.Errorf("line %d: %w", line, err)
		}
		counts[id]++
		mostCommonIDs = updateMostCommon(mostCommonIDs, id, counts)
	}
	if err := scanner.Err(); err != nil {
		return frequencyResult{}, fmt.Errorf("reading product IDs: %w", err)
	}
	if len(counts) < groupSize {
		return frequencyResult{}, fmt.Errorf("need at least %d distinct product IDs, got %d", groupSize, len(counts))
	}

	return frequencyResult{
		mostCommonIDs:  mostCommonIDs,
		leastCommonIDs: selectLeastCommon(counts),
	}, nil
}

func selectLeastCommon(counts map[int]int) []int {
	ranksLower := func(a, b int) bool {
		if counts[a] == counts[b] {
			return a < b
		}
		return counts[a] < counts[b]
	}

	leastCommonIDs := make([]int, 0, groupSize)
	for id := range counts {
		if len(leastCommonIDs) < groupSize {
			leastCommonIDs = append(leastCommonIDs, id)
			continue
		}
		replaceIndex := 0
		for i := 1; i < len(leastCommonIDs); i++ {
			if ranksLower(leastCommonIDs[replaceIndex], leastCommonIDs[i]) {
				replaceIndex = i
			}
		}
		if ranksLower(id, leastCommonIDs[replaceIndex]) {
			leastCommonIDs[replaceIndex] = id
		}
	}
	return leastCommonIDs
}

func updateMostCommon(mostCommonIDs []int, id int, counts map[int]int) []int {
	if slices.Contains(mostCommonIDs, id) {
		return mostCommonIDs
	}
	if len(mostCommonIDs) < groupSize {
		return append(mostCommonIDs, id)
	}
	// Only this ID gained a count, so any ID it overtakes is tied for last.
	for i, current := range mostCommonIDs {
		if counts[id] > counts[current] {
			mostCommonIDs[i] = id
			break
		}
	}
	return mostCommonIDs
}

func mul(ids []int) int {
	product := 1
	for _, id := range ids {
		product *= id
	}
	return product
}
