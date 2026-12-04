package main

import "testing"

func TestExamples(t *testing.T) {
	for p, want := range map[string]int{"obbvb": 16, "roygbv": 11, "vbgyor": 30, "vvvvvv": 35} {
		if got := calculateTotalDistance(p); got != want {
			t.Errorf("part1 %s: got %d want %d", p, got, want)
		}
	}
	for p, want := range map[string]int{"rybryb": 32, "vrvbvg": 33, "groovyyoyo": 55, "roygbvroygbvroygbv": 103} {
		if got := calculateMaxDistance(p); got != want {
			t.Errorf("part2 %s: got %d want %d", p, got, want)
		}
	}
}
