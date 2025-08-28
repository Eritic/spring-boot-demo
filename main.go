package main

import "fmt"

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

// PreorderDFS performs depth-first traversal in preorder (Node, Left, Right)
func PreorderDFS(root *TreeNode) []int {
	result := []int{}
	var traverse func(node *TreeNode)
	traverse = func(node *TreeNode) {
		if node == nil {
			return
		}
		result = append(result, node.Val)
		traverse(node.Left)
		traverse(node.Right)
	}
	traverse(root)
	return result
}

// InorderDFS performs depth-first traversal in inorder (Left, Node, Right)
func InorderDFS(root *TreeNode) []int {
	result := []int{}
	var traverse func(node *TreeNode)
	traverse = func(node *TreeNode) {
		if node == nil {
			return
		}
		traverse(node.Left)
		result = append(result, node.Val)
		traverse(node.Right)
	}
	traverse(root)
	return result
}

// PostorderDFS performs depth-first traversal in postorder (Left, Right, Node)
func PostorderDFS(root *TreeNode) []int {
	result := []int{}
	var traverse func(node *TreeNode)
	traverse = func(node *TreeNode) {
		if node == nil {
			return
		}
		traverse(node.Left)
		traverse(node.Right)
		result = append(result, node.Val)
	}
	traverse(root)
	return result
}

// PreorderDFSIterative performs preorder DFS using an explicit stack
func PreorderDFSIterative(root *TreeNode) []int {
	if root == nil {
		return nil
	}
	result := []int{}
	stack := []*TreeNode{root}
	for len(stack) > 0 {
		n := len(stack) - 1
		node := stack[n]
		stack = stack[:n]
		result = append(result, node.Val)
		if node.Right != nil {
			stack = append(stack, node.Right)
		}
		if node.Left != nil {
			stack = append(stack, node.Left)
		}
	}
	return result
}

func main() {
	// Build a sample tree:
	//        1
	//      /   \
	//     2     3
	//    / \   / \
	//   4   5 6   7
	root := &TreeNode{Val: 1}
	root.Left = &TreeNode{Val: 2}
	root.Right = &TreeNode{Val: 3}
	root.Left.Left = &TreeNode{Val: 4}
	root.Left.Right = &TreeNode{Val: 5}
	root.Right.Left = &TreeNode{Val: 6}
	root.Right.Right = &TreeNode{Val: 7}

	fmt.Println("Preorder (recursive):", PreorderDFS(root))
	fmt.Println("Inorder (recursive):", InorderDFS(root))
	fmt.Println("Postorder (recursive):", PostorderDFS(root))
	fmt.Println("Preorder (iterative):", PreorderDFSIterative(root))
}

