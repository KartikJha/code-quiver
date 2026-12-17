package guidetocp

import (
	"strconv"
	"strings"
)

// GenPermutations generates all permutations of nums using recursion with backtracking.
func GenPermutations(nums []int) [][]int {
	var result [][]int
	var backtrack func(curr []int, used []bool)
	backtrack = func(curr []int, used []bool) {
		if len(curr) == len(nums) {
			perm := make([]int, len(curr))
			copy(perm, curr)
			result = append(result, perm)
			return
		}
		for i := 0; i < len(nums); i++ {
			if used[i] {
				continue
			}
			used[i] = true
			curr = append(curr, nums[i])
			backtrack(curr, used)
			curr = curr[:len(curr)-1]
			used[i] = false
		}
	}
	backtrack([]int{}, make([]bool, len(nums)))
	return result
}

// ParsePermutationsInput parses a comma-separated string of integers into a []int slice.
// Example: "1,2,3" -> []int{1, 2, 3}
func ParsePermutationsInput(s string) []int {
	s = strings.TrimSpace(s)
	if s == "" {
		return []int{}
	}
	parts := strings.Split(s, ",")
	nums := make([]int, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		n, err := strconv.Atoi(p)
		if err != nil {
			continue
		}
		nums = append(nums, n)
	}
	return nums
}

// SolvePermutations is a convenience wrapper around GenPermutations that generates
// all permutations of the given input slice and returns them.
func SolvePermutations(nums []int) [][]int {
	if len(nums) == 0 {
		return [][]int{}
	}
	return GenPermutations(nums)
}
