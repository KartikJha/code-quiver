package guidetocp

import (
	"container/heap"
	"strconv"
	"strings"
)

// HeapOperation represents a heap operation.
type HeapOperation struct {
	Op   string // "push", "pop", "peek", "len", "empty"
	Item int
}

// HeapResult represents the result of a heap operation.
type HeapResult struct {
	Op   string
	Item int
	Ok   bool
	Len  int
}

// IntHeap is a min-heap of integers.
type IntHeap []int

func (h IntHeap) Len() int           { return len(h) }
func (h IntHeap) Less(i, j int) bool { return h[i] < h[j] } // min-heap
func (h IntHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *IntHeap) Push(x any) {
	*h = append(*h, x.(int))
}

func (h *IntHeap) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[:n-1]
	return x
}

// MaxIntHeap is a max-heap of integers.
type MaxIntHeap []int

func (h MaxIntHeap) Len() int           { return len(h) }
func (h MaxIntHeap) Less(i, j int) bool { return h[i] > h[j] } // max-heap
func (h MaxIntHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *MaxIntHeap) Push(x any) {
	*h = append(*h, x.(int))
}

func (h *MaxIntHeap) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[:n-1]
	return x
}

// ParseHeapInput parses heap operations from input string.
// Format: each line is "OP [ITEM]"
// Example:
//   push 5
//   push 1
//   push 3
//   pop
//   peek
//   len
func ParseHeapInput(s string) []HeapOperation {
	s = strings.TrimSpace(s)
	if s == "" {
		return []HeapOperation{}
	}
	lines := strings.Split(s, "\n")
	ops := make([]HeapOperation, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.Fields(line)
		if len(parts) == 0 {
			continue
		}
		op := HeapOperation{Op: strings.ToLower(parts[0])}
		if len(parts) > 1 {
			v, err := strconv.Atoi(parts[1])
			if err == nil {
				op.Item = v
			}
		}
		ops = append(ops, op)
	}
	return ops
}

// SolveHeap executes min-heap operations and returns results.
func SolveHeap(ops []HeapOperation) []HeapResult {
	h := &IntHeap{}
	heap.Init(h)
	results := make([]HeapResult, 0, len(ops))

	for _, op := range ops {
		switch op.Op {
		case "push":
			heap.Push(h, op.Item)
			results = append(results, HeapResult{Op: "push", Item: op.Item})

		case "pop":
			if h.Len() > 0 {
				item := heap.Pop(h).(int)
				results = append(results, HeapResult{Op: "pop", Item: item, Ok: true})
			} else {
				results = append(results, HeapResult{Op: "pop", Ok: false})
			}

		case "peek":
			if h.Len() > 0 {
				results = append(results, HeapResult{Op: "peek", Item: (*h)[0], Ok: true})
			} else {
				results = append(results, HeapResult{Op: "peek", Ok: false})
			}

		case "len":
			results = append(results, HeapResult{Op: "len", Len: h.Len()})

		case "empty":
			results = append(results, HeapResult{Op: "empty", Ok: h.Len() == 0})

		default:
			results = append(results, HeapResult{Op: op.Op})
		}
	}
	return results
}

// SolveMaxHeap executes max-heap operations and returns results.
func SolveMaxHeap(ops []HeapOperation) []HeapResult {
	h := &MaxIntHeap{}
	heap.Init(h)
	results := make([]HeapResult, 0, len(ops))

	for _, op := range ops {
		switch op.Op {
		case "push":
			heap.Push(h, op.Item)
			results = append(results, HeapResult{Op: "push", Item: op.Item})

		case "pop":
			if h.Len() > 0 {
				item := heap.Pop(h).(int)
				results = append(results, HeapResult{Op: "pop", Item: item, Ok: true})
			} else {
				results = append(results, HeapResult{Op: "pop", Ok: false})
			}

		case "peek":
			if h.Len() > 0 {
				results = append(results, HeapResult{Op: "peek", Item: (*h)[0], Ok: true})
			} else {
				results = append(results, HeapResult{Op: "peek", Ok: false})
			}

		case "len":
			results = append(results, HeapResult{Op: "len", Len: h.Len()})

		case "empty":
			results = append(results, HeapResult{Op: "empty", Ok: h.Len() == 0})

		default:
			results = append(results, HeapResult{Op: op.Op})
		}
	}
	return results
}