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

Full description: [day-1.md](day-1.md).

### Approach

1. Read the IDs.
2. Count occurrences of each ID.
3. Sort IDs by frequency (descending, ties broken by lower ID).
4. Multiply the first three (part 1) or the last three (part 2).

### Run

```bash
go run day-1.go
```

### Test

```bash
go test day-1.go day-1_test.go
```
