package guidetocp

import (
	"strconv"
	"strings"
)

// ParseNQueensInput parses a string into board size N.
// Example: "4" -> 4
func ParseNQueensInput(s string) int {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0
	}
	return n
}

// CountNQueens returns the number of valid N-Queens placements on an NxN board.
// Uses backtracking with column, diagonal, and anti-diagonal tracking.
func CountNQueens(n int) int {
	if n <= 0 {
		return 0
	}

	cols := make([]bool, n)
	diag1 := make([]bool, 2*n-1) // row + col (top-left to bottom-right diagonals)
	diag2 := make([]bool, 2*n-1) // row - col + n - 1 (top-right to bottom-left diagonals)

	count := 0

	var place func(row int)
	place = func(row int) {
		if row == n {
			count++
			return
		}

		for col := 0; col < n; col++ {
			d1 := row + col
			d2 := row - col + n - 1

			if cols[col] || diag1[d1] || diag2[d2] {
				continue
			}

			// Place queen
			cols[col] = true
			diag1[d1] = true
			diag2[d2] = true

			place(row + 1)

			// Backtrack
			cols[col] = false
			diag1[d1] = false
			diag2[d2] = false
		}
	}

	place(0)
	return count
}

