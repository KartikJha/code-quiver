package guidetocp

import (
	"strconv"
	"strings"
)

// GenSubsets generates all subsets of main_set using recursion.
// mode "e" = exclude current element, mode "i" = include current element.
func GenSubsets(
	main_set []int,
	i int,
	mode string,
	curr_subset []int,
	result_set [][]int,
) [][]int {

	if len(main_set) == i {
		result_set = append(result_set, curr_subset)
		return result_set
	}

	// Exclude current element
	result_set = GenSubsets(main_set, i+1, "e", curr_subset, result_set)

	// Include current element
	updated_curr_subset := make([]int, len(curr_subset)+1)
	copy(updated_curr_subset, curr_subset)
	updated_curr_subset[len(curr_subset)] = main_set[i]

	result_set = GenSubsets(main_set, i+1, "i", updated_curr_subset, result_set)

	return result_set
}

// ParseSubsetsInput parses a comma-separated string of integers into a []int slice.
// Example: "1,2,3" -> []int{1, 2, 3}
func ParseSubsetsInput(s string) []int {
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

// SolveSubsets is a convenience wrapper around GenSubsets that generates
// all subsets of the given input slice and returns them.
func SolveSubsets(nums []int) [][]int {
	if len(nums) == 0 {
		return [][]int{}
	}
	result := GenSubsets(nums, 0, "", []int{}, [][]int{})
	return result
}
