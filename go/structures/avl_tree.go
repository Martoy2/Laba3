package structures

import "strings"

// AVLTree — сбалансированное дерево поиска: высоты поддеревьев отличаются не больше чем на 1.
type AVLTree struct {
	root *TreeNode
	sz   int
}

func NewAVLTree(values ...string) *AVLTree {
	t := &AVLTree{}
	for _, value := range values {
		t.Insert(value)
	}
	return t
}

func isNumber(text string) bool {
	start := 0
	if text != "" && text[0] == '-' {
		start = 1
	}
	if start == len(text) {
		return false
	}

	for i := start; i < len(text); i++ {
		if text[i] < '0' || text[i] > '9' {
			return false
		}
	}
	return true
}

// trimZeros убирает ведущие нули, но оставляет хотя бы одну цифру.
func trimZeros(digits string) string {
	i := 0
	for i < len(digits)-1 && digits[i] == '0' {
		i++
	}
	return digits[i:]
}

func compareNumbers(a, b string) int {
	negativeA := a[0] == '-'
	negativeB := b[0] == '-'
	digitsA := a
	if negativeA {
		digitsA = a[1:]
	}
	digitsB := b
	if negativeB {
		digitsB = b[1:]
	}

	digitsA = trimZeros(digitsA)
	digitsB = trimZeros(digitsB)

	if digitsA == "0" {
		negativeA = false
	}
	if digitsB == "0" {
		negativeB = false
	}

	if negativeA != negativeB {
		if negativeA {
			return -1
		}
		return 1
	}

	result := 0
	if len(digitsA) != len(digitsB) {
		if len(digitsA) < len(digitsB) {
			result = -1
		} else {
			result = 1
		}
	} else {
		result = strings.Compare(digitsA, digitsB)
	}

	if negativeA {
		return -result
	}
	return result
}

func compare(a, b string) int { // O(длины строки)
	numberA := isNumber(a)
	numberB := isNumber(b)

	if numberA && numberB {
		result := compareNumbers(a, b)
		if result != 0 {
			return result
		}
	} else if numberA != numberB {
		if numberA {
			return -1
		}
		return 1
	}

	return strings.Compare(a, b)
}

func heightOf(node *TreeNode) int { // O(1)
	if node == nil {
		return 0
	}
	return node.Height
}

func balanceOf(node *TreeNode) int { // O(1)
	return heightOf(node.Left) - heightOf(node.Right)
}

func updateHeight(node *TreeNode) { // O(1)
	node.Height = 1 + max(heightOf(node.Left), heightOf(node.Right))
}

func rotateLeft(node *TreeNode) *TreeNode { // O(1)
	right := node.Right
	node.Right = right.Left
	right.Left = node
	updateHeight(node)
	updateHeight(right)
	return right
}

func rotateRight(node *TreeNode) *TreeNode { // O(1)
	left := node.Left
	node.Left = left.Right
	left.Right = node
	updateHeight(node)
	updateHeight(left)
	return left
}

func rebalance(node *TreeNode) *TreeNode { // O(1) - максимум 2 поворота
	updateHeight(node)
	balance := balanceOf(node)

	if balance > 1 {
		if balanceOf(node.Left) < 0 {
			node.Left = rotateLeft(node.Left)
		}
		return rotateRight(node)
	}

	if balance < -1 {
		if balanceOf(node.Right) > 0 {
			node.Right = rotateRight(node.Right)
		}
		return rotateLeft(node)
	}

	return node
}

func insertNode(node *TreeNode, value string, inserted *bool) *TreeNode { // O(log n)
	if node == nil {
		*inserted = true
		return &TreeNode{Value: value, Height: 1}
	}

	cmp := compare(value, node.Value)
	if cmp < 0 {
		node.Left = insertNode(node.Left, value, inserted)
	} else if cmp > 0 {
		node.Right = insertNode(node.Right, value, inserted)
	} else {
		return node
	}

	return rebalance(node)
}

func removeNode(node *TreeNode, value string, removed *bool) *TreeNode { // O(log n)
	if node == nil {
		return nil
	}

	cmp := compare(value, node.Value)
	if cmp < 0 {
		node.Left = removeNode(node.Left, value, removed)
	} else if cmp > 0 {
		node.Right = removeNode(node.Right, value, removed)
	} else {
		*removed = true

		if node.Left == nil {
			return node.Right
		}
		if node.Right == nil {
			return node.Left
		}

		successor := node.Right
		for successor.Left != nil {
			successor = successor.Left
		}

		successorValue := successor.Value
		successorRemoved := false
		node.Right = removeNode(node.Right, successorValue, &successorRemoved)
		node.Value = successorValue
	}

	return rebalance(node)
}

func copyNode(node *TreeNode) *TreeNode {
	if node == nil {
		return nil
	}
	return &TreeNode{Value: node.Value, Left: copyNode(node.Left), Right: copyNode(node.Right), Height: node.Height}
}

func (t *AVLTree) Insert(value string) bool { // O(log n)
	inserted := false
	t.root = insertNode(t.root, value, &inserted)
	if inserted {
		t.sz++
	}
	return inserted
}

func (t *AVLTree) Remove(value string) bool { // O(log n)
	removed := false
	t.root = removeNode(t.root, value, &removed)
	if removed {
		t.sz--
	}
	return removed
}

func (t *AVLTree) Find(value string) bool { // O(log n)
	cur := t.root
	for cur != nil {
		cmp := compare(value, cur.Value)
		if cmp == 0 {
			return true
		}
		if cmp < 0 {
			cur = cur.Left
		} else {
			cur = cur.Right
		}
	}
	return false
}

// Copy — аналог конструктора копирования из C++.
func (t *AVLTree) Copy() *AVLTree { // O(n)
	return &AVLTree{root: copyNode(t.root), sz: t.sz}
}

func (t *AVLTree) Size() int { // O(1)
	return t.sz
}

func (t *AVLTree) Empty() bool { // O(1)
	return t.sz == 0
}

func (t *AVLTree) Height() int { // O(1)
	return heightOf(t.root)
}

func (t *AVLTree) Clear() { // O(1) - узлы соберёт сборщик мусора
	t.root = nil
	t.sz = 0
}

func write(b *strings.Builder, value string, first *bool) {
	if !*first {
		b.WriteString(", ")
	}
	b.WriteString(value)
	*first = false
}

func inorder(b *strings.Builder, node *TreeNode, first *bool) { // O(n)
	if node == nil {
		return
	}
	inorder(b, node.Left, first)
	write(b, node.Value, first)
	inorder(b, node.Right, first)
}

func preorder(b *strings.Builder, node *TreeNode, first *bool) { // O(n)
	if node == nil {
		return
	}
	write(b, node.Value, first)
	preorder(b, node.Left, first)
	preorder(b, node.Right, first)
}

func postorder(b *strings.Builder, node *TreeNode, first *bool) { // O(n)
	if node == nil {
		return
	}
	postorder(b, node.Left, first)
	postorder(b, node.Right, first)
	write(b, node.Value, first)
}

func (t *AVLTree) InorderString() string { // O(n)
	var b strings.Builder
	first := true
	b.WriteByte('[')
	inorder(&b, t.root, &first)
	b.WriteByte(']')
	return b.String()
}

func (t *AVLTree) PreorderString() string { // O(n)
	var b strings.Builder
	first := true
	b.WriteByte('[')
	preorder(&b, t.root, &first)
	b.WriteByte(']')
	return b.String()
}

func (t *AVLTree) PostorderString() string { // O(n)
	var b strings.Builder
	first := true
	b.WriteByte('[')
	postorder(&b, t.root, &first)
	b.WriteByte(']')
	return b.String()
}

func (t *AVLTree) LevelOrderString() string { // O(n), очередь до n узлов
	var b strings.Builder
	b.WriteByte('[')
	if t.root != nil {
		queue := []*TreeNode{t.root}
		for head := 0; head < len(queue); head++ {
			node := queue[head]
			if head > 0 {
				b.WriteString(", ")
			}
			b.WriteString(node.Value)
			if node.Left != nil {
				queue = append(queue, node.Left)
			}
			if node.Right != nil {
				queue = append(queue, node.Right)
			}
		}
	}
	b.WriteByte(']')
	return b.String()
}

func (t *AVLTree) Type() byte {
	return 'T'
}

func serializePreorder(b *strings.Builder, node *TreeNode) { // O(n)
	if node == nil {
		return
	}
	if b.Len() > 0 {
		b.WriteByte(' ')
	}
	b.WriteString(EscapeValue(node.Value))
	serializePreorder(b, node.Left)
	serializePreorder(b, node.Right)
}

func (t *AVLTree) Serialize() string { // O(n)
	var b strings.Builder
	serializePreorder(&b, t.root)
	return b.String()
}

func buildPreorder(values []string, index *int, lower, upper *string) *TreeNode { // O(n)
	if *index >= len(values) {
		return nil
	}

	value := values[*index]
	if (lower != nil && compare(value, *lower) <= 0) ||
		(upper != nil && compare(value, *upper) >= 0) {
		return nil
	}

	node := &TreeNode{Value: value, Height: 1}
	*index++
	node.Left = buildPreorder(values, index, lower, &node.Value)
	node.Right = buildPreorder(values, index, &node.Value, upper)
	return node
}

func fixHeights(node *TreeNode) int { // O(n)
	if node == nil {
		return 0
	}

	left := fixHeights(node.Left)
	right := fixHeights(node.Right)
	if left < 0 || right < 0 || left-right > 1 || right-left > 1 {
		return -1
	}

	node.Height = 1 + max(left, right)
	return node.Height
}

func (t *AVLTree) Deserialize(line string) { // O(n), при битом файле O(n log n)
	t.Clear()

	var values []string
	for _, token := range SplitFields(line) {
		values = append(values, UnescapeValue(token))
	}

	index := 0
	t.root = buildPreorder(values, &index, nil, nil)
	t.sz = index

	if index != len(values) || fixHeights(t.root) < 0 {
		t.Clear()
		for _, value := range values {
			t.Insert(value)
		}
	}
}

func (t *AVLTree) String() string { // O(n)
	return t.InorderString()
}
