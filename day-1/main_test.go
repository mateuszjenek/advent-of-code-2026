package main

import (
	"os"
	"slices"
	"testing"
)

func TestSolvePuzzleInputs(t *testing.T) {
	for _, tt := range []struct {
		file                                  string
		most, least                           []int
		mostMulProductIds, leastMulProductIds int
	}{
		{"testdata/example_product_ids.txt", []int{57, 76, 43}, []int{55, 45, 78}, 186276, 193050},
		{"testdata/puzzle_product_ids.txt", []int{890, 267, 768}, []int{224, 657, 938}, 182499840, 138043584},
	} {
		t.Run(tt.file, func(t *testing.T) {
			f, err := os.Open(tt.file)
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			got, err := solve(f)
			if err != nil {
				t.Fatal(err)
			}
			checkGroup(t, "most common", got.mostCommonIDs, tt.most, tt.mostMulProductIds)
			checkGroup(t, "least common", got.leastCommonIDs, tt.least, tt.leastMulProductIds)
		})
	}
}

func checkGroup(t *testing.T, name string, got, want []int, wantMul int) {
	t.Helper()
	sortedGot := slices.Sorted(slices.Values(got))
	sortedWant := slices.Sorted(slices.Values(want))
	if !slices.Equal(sortedGot, sortedWant) {
		t.Errorf("%s IDs = %v, want %v", name, got, want)
	}
	if product := mul(got); product != wantMul {
		t.Errorf("%s product = %d, want %d", name, product, wantMul)
	}
}
