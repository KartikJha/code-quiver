package guidetocp

import (
	"strconv"
	"strings"
)

// SetOperation represents a single set operation.
type SetOperation struct {
	Op    string // "add", "remove", "contains", "len", "clear", "union", "intersection"
	Item  string
	SetID int    // 0 or 1 for union/intersection between two sets
}

// SetResult represents the result of a set operation.
type SetResult struct {
	Op      string
	Item    string
	Ok      bool
	Len     int
	Members []string
}

// ParseSetInput parses set operations from input string.
// Format: each line is "OP ITEM [SET_ID]"
// Example:
//   add apple
//   add banana
//   contains apple
//   len
//   remove banana
func ParseSetInput(s string) []SetOperation {
	s = strings.TrimSpace(s)
	if s == "" {
		return []SetOperation{}
	}
	lines := strings.Split(s, "\n")
	ops := make([]SetOperation, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.Fields(line)
		if len(parts) == 0 {
			continue
		}
		op := SetOperation{Op: strings.ToLower(parts[0])}
		if len(parts) > 1 {
			op.Item = parts[1]
		}
		if len(parts) > 2 {
			id, err := strconv.Atoi(parts[2])
			if err == nil {
				op.SetID = id
			}
		}
		ops = append(ops, op)
	}
	return ops
}

// SolveSet executes set operations using map[T]struct{} pattern.
func SolveSet(ops []SetOperation) []SetResult {
	setA := make(map[string]struct{})
	setB := make(map[string]struct{})
	results := make([]SetResult, 0, len(ops))

	for _, op := range ops {
		switch op.Op {
		case "add":
			target := setA
			if op.SetID == 1 {
				target = setB
			}
			target[op.Item] = struct{}{}
			results = append(results, SetResult{Op: "add", Item: op.Item})

		case "remove":
			target := setA
			if op.SetID == 1 {
				target = setB
			}
			delete(target, op.Item)
			results = append(results, SetResult{Op: "remove", Item: op.Item})

		case "contains":
			target := setA
			if op.SetID == 1 {
				target = setB
			}
			_, ok := target[op.Item]
			results = append(results, SetResult{Op: "contains", Item: op.Item, Ok: ok})

		case "len":
			target := setA
			if op.SetID == 1 {
				target = setB
			}
			results = append(results, SetResult{Op: "len", Len: len(target)})

		case "clear":
			target := setA
			if op.SetID == 1 {
				target = setB
			}
			for k := range target {
				delete(target, k)
			}
			results = append(results, SetResult{Op: "clear"})

		case "union":
			union := make(map[string]struct{})
			for k := range setA {
				union[k] = struct{}{}
			}
			for k := range setB {
				union[k] = struct{}{}
			}
			members := make([]string, 0, len(union))
			for k := range union {
				members = append(members, k)
			}
			results = append(results, SetResult{Op: "union", Members: members})

		case "intersection":
			intersection := make(map[string]struct{})
			for k := range setA {
				if _, ok := setB[k]; ok {
					intersection[k] = struct{}{}
				}
			}
			members := make([]string, 0, len(intersection))
			for k := range intersection {
				members = append(members, k)
			}
			results = append(results, SetResult{Op: "intersection", Members: members})

		default:
			results = append(results, SetResult{Op: op.Op})
		}
	}
	return results
}