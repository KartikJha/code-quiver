package main

import (
	"fmt"

	programs "github.com/KartikJha/code-quiver/go/compcoding/programs"
	guidetocp "github.com/KartikJha/code-quiver/go/compcoding/programs/guidetocp"
)

func main() {
	fmt.Println("=== Subsets ===")
	programs.ReadInput(guidetocp.ParseSubsetsInput, guidetocp.SolveSubsets)
	fmt.Println("=== Permutations ===")
	programs.ReadInput(guidetocp.ParsePermutationsInput, guidetocp.SolvePermutations)
	fmt.Println("=== N-Queens ===")
	programs.ReadInput(guidetocp.ParseNQueensInput, guidetocp.CountNQueens)
	fmt.Println("=== Maps ===")
	programs.ReadInput(guidetocp.ParseMapInput, guidetocp.SolveMap)
	fmt.Println("=== Sets ===")
	programs.ReadInput(guidetocp.ParseSetInput, guidetocp.SolveSet)
	fmt.Println("=== Queue ===")
	programs.ReadInput(guidetocp.ParseQueueInput, guidetocp.SolveQueue)
	fmt.Println("=== Heap ===")
	programs.ReadInput(guidetocp.ParseHeapInput, guidetocp.SolveHeap)
	fmt.Println("=== Trees ===")
	programs.ReadInput(guidetocp.ParseTreeInput, guidetocp.SolveTree)
}
