package guidetocp

import (
	"strconv"
	"strings"
)

// TreeNode represents a node in a binary tree.
type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

// TreeOperation represents a tree operation from input.
type TreeOperation struct {
	Op   string // "insert", "search", "depth", "inorder", "preorder", "postorder", "levelorder"
	Val  int
}

// TreeResult represents the result of a tree operation.
type TreeResult struct {
	Op      string
	Val     int
	Found   bool
	Depth   int
	Values  []int
}

// InsertBST inserts a value into a binary search tree.
func InsertBST(root *TreeNode, val int) *TreeNode {
	if root == nil {
		return &TreeNode{Val: val}
	}
	if val < root.Val {
		root.Left = InsertBST(root.Left, val)
	} else {
		root.Right = InsertBST(root.Right, val)
	}
	return root
}

// SearchBST searches for a value in a binary search tree.
func SearchBST(root *TreeNode, val int) bool {
	if root == nil {
		return false
	}
	if root.Val == val {
		return true
	}
	if val < root.Val {
		return SearchBST(root.Left, val)
	}
	return SearchBST(root.Right, val)
}

// MaxDepth returns the maximum depth of a binary tree.
func MaxDepth(root *TreeNode) int {
	if root == nil {
		return 0
	}
	left := MaxDepth(root.Left)
	right := MaxDepth(root.Right)
	if left > right {
		return left + 1
	}
	return right + 1
}

// InOrderTraversal performs left-root-right traversal.
func InOrderTraversal(root *TreeNode, result *[]int) {
	if root == nil {
		return
	}
	InOrderTraversal(root.Left, result)
	*result = append(*result, root.Val)
	InOrderTraversal(root.Right, result)
}

// PreOrderTraversal performs root-left-right traversal.
func PreOrderTraversal(root *TreeNode, result *[]int) {
	if root == nil {
		return
	}
	*result = append(*result, root.Val)
	PreOrderTraversal(root.Left, result)
	PreOrderTraversal(root.Right, result)
}

// PostOrderTraversal performs left-right-root traversal.
func PostOrderTraversal(root *TreeNode, result *[]int) {
	if root == nil {
		return
	}
	PostOrderTraversal(root.Left, result)
	PostOrderTraversal(root.Right, result)
	*result = append(*result, root.Val)
}

// LevelOrderTraversal performs breadth-first traversal using a queue.
func LevelOrderTraversal(root *TreeNode, result *[]int) {
	if root == nil {
		return
	}
	queue := []*TreeNode{root}
	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]
		*result = append(*result, node.Val)
		if node.Left != nil {
			queue = append(queue, node.Left)
		}
		if node.Right != nil {
			queue = append(queue, node.Right)
		}
	}
}

// ParseTreeInput parses tree operations from input string.
// Format: each line is "OP [VAL]"
// Example:
//   insert 5
//   insert 3
//   insert 7
//   search 3
//   depth
//   inorder
func ParseTreeInput(s string) []TreeOperation {
	s = strings.TrimSpace(s)
	if s == "" {
		return []TreeOperation{}
	}
	lines := strings.Split(s, "\n")
	ops := make([]TreeOperation, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.Fields(line)
		if len(parts) == 0 {
			continue
		}
		op := TreeOperation{Op: strings.ToLower(parts[0])}
		if len(parts) > 1 {
			v, err := strconv.Atoi(parts[1])
			if err == nil {
				op.Val = v
			}
		}
		ops = append(ops, op)
	}
	return ops
}

// SolveTree executes tree operations and returns results.
func SolveTree(ops []TreeOperation) []TreeResult {
	var root *TreeNode
	results := make([]TreeResult, 0, len(ops))

	for _, op := range ops {
		switch op.Op {
		case "insert":
			root = InsertBST(root, op.Val)
			results = append(results, TreeResult{Op: "insert", Val: op.Val})

		case "search":
			found := SearchBST(root, op.Val)
			results = append(results, TreeResult{Op: "search", Val: op.Val, Found: found})

		case "depth":
			results = append(results, TreeResult{Op: "depth", Depth: MaxDepth(root)})

		case "inorder":
			var vals []int
			InOrderTraversal(root, &vals)
			results = append(results, TreeResult{Op: "inorder", Values: vals})

		case "preorder":
			var vals []int
			PreOrderTraversal(root, &vals)
			results = append(results, TreeResult{Op: "preorder", Values: vals})

		case "postorder":
			var vals []int
			PostOrderTraversal(root, &vals)
			results = append(results, TreeResult{Op: "postorder", Values: vals})

		case "levelorder":
			var vals []int
			LevelOrderTraversal(root, &vals)
			results = append(results, TreeResult{Op: "levelorder", Values: vals})

		default:
			results = append(results, TreeResult{Op: op.Op})
		}
	}
	return results
}