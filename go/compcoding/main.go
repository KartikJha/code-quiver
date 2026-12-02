package main

import (
	"fmt"
	"bufio"
	"strconv"
	"strings"
	"os"
	
	guidetocp "github.com/KartikJha/code-quiver/go/compcoding/programs/guidetocp"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	test_cases := 0
	fmt.Println("Enter number of test cases: ")		
	if scanner.Scan() {
		test_cases, _ = strconv.Atoi(scanner.Text()) 
	}
	
	for test_cases != 0 {
 		fmt.Println("Enter the set elements separated by a comma: ")	
		subset_s := ""
		if scanner.Scan() {
			subset_s = scanner.Text()
		}
		subset_s_a := strings.Split(subset_s, ",")
		subset_i_a := make([]int, len(subset_s_a))
		for _, ele := range subset_s_a {
			trimmed_i_ele, _ := strconv.Atoi(strings.TrimSpace(ele))
			subset_i_a = append(subset_i_a, trimmed_i_ele)
		}
		result := make([][]int, 1 << len(subset_i_a))
		curr_subset := []int{}
		guidetocp.GenSubsets(subset_i_a, 1, "e", curr_subset, result)
		curr_subset_i := []int{subset_i_a[0]}
		guidetocp.GenSubsets(subset_i_a, 1, "i", curr_subset_i, result)
		fmt.Printf("The count of subsets: %d \n\n The subsets are: %v", len(result), result)
		test_cases--
	}
}
