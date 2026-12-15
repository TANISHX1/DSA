/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func bstFromPreorder(preorder []int) *TreeNode {
	var root *TreeNode
	for _,val := range preorder {
		root = bst(root, val)
	}
	return root
}

func bst(root *TreeNode, Val int) *TreeNode {
	if root == nil {
		root = &TreeNode{
			Val: Val,
		}
		return root
	} else {

		if root.Val > Val {
			root.Left = bst(root.Left, Val)
		} else if root.Val < Val {
			root.Right = bst(root.Right, Val)
		}
	}
	return root
}
