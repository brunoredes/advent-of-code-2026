# Advent of Code

Solutions in Go.

## Day 1: Dusty Shed

The Elves need to load a Christmas train. Each crate is labeled with an ID, and you get a list of all IDs (the puzzle input, hardcoded in `readIDs`).

- **Part 1:** find the three most common IDs and multiply them.
- **Part 2:** find the three least common IDs and multiply them.

Example list:

```
57 57 55 57 76 78 57 45 43 78 43 76 43 78 57 45 57 76 43 43 76
```

| Part | IDs | Product |
|------|--------------|---------|
| 1 | 57, 43, 76 | 186276 |
| 2 | 78, 45, 55 | 193050 |

Full description: [day-1.md](days/day-1.md).

### Approach

1. Read the IDs.
2. Count occurrences of each ID.
3. Sort IDs by frequency (descending, ties broken by lower ID).
4. Multiply the first three (part 1) or the last three (part 2).

### Concepts

| Concept | Where it was used |
|---------|-------------------|
| Arrays and slices | `[]int` holds the IDs; `append` builds the list of unique IDs. |
| Hash map | Store the ID -> count pairs (`map[int]int`). |
| Frequency counting | `frequency[id]++` counts how many times each ID appears. |
| Iteration | `for range` over IDs and the classic `for` over indexes. |
| Sorting | `sort.Slice` orders IDs by frequency. |
| Custom comparator | The function passed to `sort.Slice` compares by frequency. |
| Tie-breaking | Equal frequencies are ordered by the lower ID. |
| Descending order | Most frequent first (`>` on frequency). |
| Accumulation | `result *= ids[i]` builds the product. |
| Slice indexing | `ids[i]`, `sortedIDs[:3]` and `sortedIDs[len(sortedIDs)-3:]` (indexing from the end). |
| Code reusability | Responsibilities split into small functions (read, count, sort, multiply); the sorted result is reused by both parts. |

### Run

```bash
go run day-1.go
```

### Test

```bash
go test day-1.go day-1_test.go
```

## Day 2: Fulminating Farmland

A robot follows a program of waypoint colors on a repeating cycle of six (`r o y g b v`), starting at red.

- **Part 1:** total distance travelled following the program in order.
- **Part 2:** reorder the instructions to get the maximum possible total distance.

Examples from the puzzle:

| Part | Program | Total distance |
|------|---------|----------------|
| 1 | `obbvb` | 16 |
| 1 | `roygbv` | 11 |
| 1 | `vbgyor` | 30 |
| 1 | `vvvvvv` | 35 |
| 2 | `rybryb` (rearranged to `rrbbyy`) | 32 |
| 2 | `vrvbvg` (rearranged to `rvvvbg`) | 33 |
| 2 | `groovyyoyo` | 55 |
| 2 | `roygbvroygbvroygbv` | 103 |

Full description: [day-2.md](days/day-2.md).

### Approach

1. Map each color to its position in the cycle (`r`=0 ... `v`=5).
2. Distance between two positions: `((target - current + 5) % 6) + 1` (1 to 6; the same color costs 6).
3. Part 1: walk the program in order, summing distances and updating the current position.
4. Part 2: count how many times each color appears; at each step pick the remaining color with the largest distance from the current position, add it, and use up one occurrence.

### Concepts

| Concept | Where it was used |
|---------|-------------------|
| Hash map | Map each color to its position in the cycle; lookups like `waypoints[instruction]` and `remaining[color]`. |
| Rune | `map[rune]int`; ranging over a string yields runes. |
| String iteration | `for _, instruction := range program`. |
| Modular arithmetic | Distance on the circular track: `((target - current + 5) % 6) + 1`. |
| Circular sequence | The six colors repeat in a cycle. |
| State management | `currentPosition`, `remaining` and `totalDistance` change at each step. |
| Accumulation | `totalDistance += distance`. |
| Greedy algorithm | Part 2: at each step, pick the available color with the largest distance. |
| Frequency counting | `countInstructions` counts how many times each color appears. |
| Resource consumption | `remaining[instruction]--` uses up one occurrence per move. |
| Iterative optimization | The loop repeats the greedy choice until no instruction is left. |

### Run

```bash
go run day-2.go
```
