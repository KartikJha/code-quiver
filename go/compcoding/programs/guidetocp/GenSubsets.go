package guidetocp

func GenSubsets(
	main_set []int, 
	i int, 
	mode string, 
	curr_subset []int, 
	result_set [][]int,
) ([][]int) {
	
	if len(main_set) == i {
		result_set := append(result_set, curr_subset)
		return result_set
	}
	
	GenSubsets(main_set, i + 1, "e", curr_subset, result_set)
	
	updated_curr_subset := make([]int, len(curr_subset))
		
	copy(updated_curr_subset, curr_subset)
	
	GenSubsets(main_set, i + 1, "i", updated_curr_subset, result_set)
	
	return result_set
}
