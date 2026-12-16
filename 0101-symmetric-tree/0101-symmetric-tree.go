/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */
func isSymmetric(root *TreeNode) bool {
	if root == nil {
		return true
	}
	return ismirror(root.Left, root.Right)

}

func ismirror(root1 *TreeNode, root2 *TreeNode) bool {
	if root1 == nil && root2 == nil {
		return true
	} 
     if root1 == nil || root2 == nil {
		return false
	}
	return (root1.Val == root2.Val && ismirror(root1.Left, root2.Right) && ismirror(root1.Right, root2.Left))
}
