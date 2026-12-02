package main

import (
	"reflect"
	"testing"
)

var example = []int{57, 57, 55, 57, 76, 78, 57, 45, 43, 78, 43, 76, 43, 78, 57, 45, 57, 76, 43, 43, 76}

func TestCountOccurrences(t *testing.T) {
	got := countOccurrences(example)
	want := map[int]int{57: 6, 43: 5, 76: 4, 78: 3, 45: 2, 55: 1}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestSortByFrequency(t *testing.T) {
	got := sortByFrequency(countOccurrences(example))
	want := []int{57, 43, 76, 78, 45, 55}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestSortByFrequencyTieBreaksByID(t *testing.T) {
	got := sortByFrequency(map[int]int{9: 1, 3: 1, 5: 1})
	want := []int{3, 5, 9}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestMultiplyTopThree(t *testing.T) {
	sorted := sortByFrequency(countOccurrences(example))
	if got := multiplyTopThree(sorted); got != 186276 {
		t.Errorf("got %d, want 186276", got)
	}
}

func TestMultiplyLeastThree(t *testing.T) {
	sorted := sortByFrequency(countOccurrences(example))
	if got := multiplyLeastThree(sorted); got != 193050 {
		t.Errorf("got %d, want 193050", got)
	}
}

func TestReadIDsNotEmpty(t *testing.T) {
	if len(readIDs()) == 0 {
		t.Error("readIDs returned no IDs")
	}
}
