package guidetocp

import (
	"strconv"
	"strings"
)

// QueueOperation represents a queue operation.
type QueueOperation struct {
	Op   string // "enqueue", "dequeue", "peek", "len", "empty"
	Item int
}

// QueueResult represents the result of a queue operation.
type QueueResult struct {
	Op   string
	Item int
	Ok   bool
	Len  int
}

// GenericQueue is a thread-unsafe queue implemented with a slice.
type GenericQueue[T any] struct {
	items []T
}

// NewGenericQueue creates a new empty queue.
func NewGenericQueue[T any]() *GenericQueue[T] {
	return &GenericQueue[T]{items: []T{}}
}

// Enqueue adds an item to the back of the queue.
func (q *GenericQueue[T]) Enqueue(item T) {
	q.items = append(q.items, item)
}

// Dequeue removes and returns the front item.
func (q *GenericQueue[T]) Dequeue() (T, bool) {
	if len(q.items) == 0 {
		var zero T
		return zero, false
	}
	item := q.items[0]
	q.items = q.items[1:]
	return item, true
}

// Peek returns the front item without removing it.
func (q *GenericQueue[T]) Peek() (T, bool) {
	if len(q.items) == 0 {
		var zero T
		return zero, false
	}
	return q.items[0], true
}

// Len returns the number of items in the queue.
func (q *GenericQueue[T]) Len() int {
	return len(q.items)
}

// Empty returns true if the queue is empty.
func (q *GenericQueue[T]) Empty() bool {
	return len(q.items) == 0
}

// ParseQueueInput parses queue operations from input string.
// Format: each line is "OP [ITEM]"
// Example:
//   enqueue 10
//   enqueue 20
//   peek
//   dequeue
//   len
func ParseQueueInput(s string) []QueueOperation {
	s = strings.TrimSpace(s)
	if s == "" {
		return []QueueOperation{}
	}
	lines := strings.Split(s, "\n")
	ops := make([]QueueOperation, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.Fields(line)
		if len(parts) == 0 {
			continue
		}
		op := QueueOperation{Op: strings.ToLower(parts[0])}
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

// SolveQueue executes queue operations and returns results.
func SolveQueue(ops []QueueOperation) []QueueResult {
	q := NewGenericQueue[int]()
	results := make([]QueueResult, 0, len(ops))

	for _, op := range ops {
		switch op.Op {
		case "enqueue":
			q.Enqueue(op.Item)
			results = append(results, QueueResult{Op: "enqueue", Item: op.Item})

		case "dequeue":
			item, ok := q.Dequeue()
			results = append(results, QueueResult{Op: "dequeue", Item: item, Ok: ok})

		case "peek":
			item, ok := q.Peek()
			results = append(results, QueueResult{Op: "peek", Item: item, Ok: ok})

		case "len":
			results = append(results, QueueResult{Op: "len", Len: q.Len()})

		case "empty":
			results = append(results, QueueResult{Op: "empty", Ok: q.Empty()})

		default:
			results = append(results, QueueResult{Op: op.Op})
		}
	}
	return results
}