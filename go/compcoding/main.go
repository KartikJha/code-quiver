package main

import (
	programs "github.com/KartikJha/code-quiver/go/compcoding/programs"
	guidetocp "github.com/KartikJha/code-quiver/go/compcoding/programs/guidetocp"
)

func main() {
	programs.ReadInput(guidetocp.ParseSubsetsInput, guidetocp.SolveSubsets)
}
