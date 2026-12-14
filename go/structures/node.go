package structures

type Node struct {
	Value string
	Next  *Node
}

type DNode struct {
	Value string
	Prev  *DNode
	Next  *DNode
}

type TreeNode struct {
	Value  string
	Left   *TreeNode
	Right  *TreeNode
	Height int
}
