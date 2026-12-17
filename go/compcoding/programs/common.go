package programs

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

// InputStruct is a generic input structure used by competitive programming problems.
// It holds a count N and a slice of numbers Nums.
type InputStruct struct {
	N    int64
	Nums []int64
}

// ReadInput reads multiple test cases from stdin, parses each with parseInput,
// solves with solve, and prints the result.
//
// Type parameters:
//   - T: the type of the parsed input (returned by parseInput)
//   - R: the type of the result (returned by solve)
//
// Parameters:
//   - parseInput: a function that converts a raw input string into type T
//   - solve: a function that takes parsed input of type T and returns a result of type R
func ReadInput[T any, R any](parseInput func(string) T, solve func(T) R) {
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Print("Enter number of test cases: ")
	if !scanner.Scan() {
		return
	}

	testCases, err := strconv.Atoi(scanner.Text())
	if err != nil {
		fmt.Printf("Invalid number of test cases: %v\n", err)
		return
	}

	for i := 0; i < testCases; i++ {
		fmt.Print("Enter input: ")
		if !scanner.Scan() {
			break
		}

		parsed := parseInput(scanner.Text())
		result := solve(parsed)
		fmt.Printf("Result: %v\n\n", result)
	}
}

//func StickLengths(sLS *StickLengthsStruct) int64 {
//	var operations int64 = math.MaxInt64
//	seen := make(map[int64]bool)
//
//	for _, n := range sLS.Nums {
//		isSeen := seen[n]
//
//		if !isSeen {
//			currOps := int64(0)
//			seen[n] = true
//			for _, n1 := range sLS.Nums {
//				currOps += int64(math.Abs(float64(n - n1)))	
//			}
//
//			if operations > currOps {
//				operations = currOps
//			}
//		}
//	}
//
//	return operations
//}
//

