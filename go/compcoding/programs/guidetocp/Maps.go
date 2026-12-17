package guidetocp

import (
	"strconv"
	"strings"
)

// MapOperation represents a single map operation parsed from input.
type MapOperation struct {
	Op   string // "set", "get", "delete", "len", "exists"
	Key  string
	Val  int
}

// MapResult represents the result of a map operation.
type MapResult struct {
	Op    string
	Key   string
	Value int
	Ok    bool
	Len   int
}

// ParseMapInput parses a multi-line string of map operations.
// Format: each line is "OP KEY [VALUE]"
// Example:
//   set alice 95
//   set bob 87
//   get alice
//   len
//   exists charlie
func ParseMapInput(s string) []MapOperation {
	s = strings.TrimSpace(s)
	if s == "" {
		return []MapOperation{}
	}
	lines := strings.Split(s, "\n")
	ops := make([]MapOperation, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.Fields(line)
		if len(parts) == 0 {
			continue
		}
		op := MapOperation{Op: strings.ToLower(parts[0])}
		if len(parts) > 1 {
			op.Key = parts[1]
		}
		if len(parts) > 2 {
			v, err := strconv.Atoi(parts[2])
			if err == nil {
				op.Val = v
			}
		}
		ops = append(ops, op)
	}
	return ops
}

// SolveMap executes a sequence of map operations and returns results.
func SolveMap(ops []MapOperation) []MapResult {
	m := make(map[string]int)
	results := make([]MapResult, 0, len(ops))

	for _, op := range ops {
		switch op.Op {
		case "set":
			m[op.Key] = op.Val
			results = append(results, MapResult{Op: "set", Key: op.Key, Value: op.Val})

		case "get":
			val, ok := m[op.Key]
			results = append(results, MapResult{Op: "get", Key: op.Key, Value: val, Ok: ok})

		case "delete":
			delete(m, op.Key)
			results = append(results, MapResult{Op: "delete", Key: op.Key})

		case "len":
			results = append(results, MapResult{Op: "len", Len: len(m)})

		case "exists":
			_, ok := m[op.Key]
			results = append(results, MapResult{Op: "exists", Key: op.Key, Ok: ok})

		default:
			results = append(results, MapResult{Op: op.Op, Key: op.Key})
		}
	}
	return results
}