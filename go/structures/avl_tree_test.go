package structures

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAVLTreeEmpty(t *testing.T) {
	tree := NewAVLTree()
	assert.True(t, tree.Empty())
	assert.Equal(t, 0, tree.Height())
	assert.Equal(t, "[]", tree.String())
	assert.Equal(t, "[]", tree.LevelOrderString())
}

func TestAVLTreeInsertAndFind(t *testing.T) {
	tree := NewAVLTree()
	assert.True(t, tree.Insert("5"))
	assert.True(t, tree.Insert("3"))
	assert.False(t, tree.Insert("5"))
	assert.Equal(t, 2, tree.Size())
	assert.True(t, tree.Find("3"))
	assert.False(t, tree.Find("4"))
	assert.False(t, tree.Find("9"))
}

// четыре случая поворотов: после каждого корень "2"
func TestAVLTreeRotations(t *testing.T) {
	assert.Equal(t, "[2, 1, 3]", NewAVLTree("3", "2", "1").PreorderString())
	assert.Equal(t, "[2, 1, 3]", NewAVLTree("1", "2", "3").PreorderString())
	assert.Equal(t, "[2, 1, 3]", NewAVLTree("3", "1", "2").PreorderString())
	assert.Equal(t, "[2, 1, 3]", NewAVLTree("1", "3", "2").PreorderString())
}

func TestAVLTreeStaysBalanced(t *testing.T) {
	tree := NewAVLTree()
	for i := 1; i <= 100; i++ {
		tree.Insert(strconv.Itoa(i))
	}
	assert.Equal(t, 100, tree.Size())
	assert.LessOrEqual(t, tree.Height(), 8)
}

func TestAVLTreeCompare(t *testing.T) {
	tree := NewAVLTree("b", "10", "9", "a", "-5", "-0", "0", "007", "-1", "-20")
	assert.Equal(t, "[-20, -5, -1, -0, 0, 007, 9, 10, a, b]", tree.String())
	tree.Insert("-")
	assert.True(t, tree.Find("-"))
}

func TestAVLTreeRemove(t *testing.T) {
	tree := NewAVLTree("2", "1", "3", "4")
	assert.True(t, tree.Remove("4"))
	assert.True(t, tree.Remove("3"))
	assert.False(t, tree.Remove("9"))
	assert.False(t, tree.Remove("0"))
	assert.Equal(t, "[1, 2]", tree.String())

	tree = NewAVLTree("2", "1")
	assert.True(t, tree.Remove("2"))
	assert.Equal(t, "[1]", tree.String())

	tree = NewAVLTree("4", "2", "6", "1", "3", "5", "7")
	assert.True(t, tree.Remove("4"))
	assert.Equal(t, "[1, 2, 3, 5, 6, 7]", tree.String())

	tree = NewAVLTree("2", "1", "3", "4")
	tree.Remove("1")
	assert.Equal(t, "[3, 2, 4]", tree.PreorderString())
}

func TestAVLTreeTraversals(t *testing.T) {
	tree := NewAVLTree("2", "1", "3")
	assert.Equal(t, "[1, 3, 2]", tree.PostorderString())
	assert.Equal(t, "[2, 1, 3]", tree.LevelOrderString())
}

func TestAVLTreeCopyClearType(t *testing.T) {
	tree := NewAVLTree("1", "2", "3")
	copied := tree.Copy()
	copied.Insert("4")
	assert.Equal(t, 3, tree.Size())
	assert.Equal(t, 4, copied.Size())
	assert.Equal(t, byte('T'), tree.Type())
	tree.Clear()
	assert.True(t, tree.Empty())
}

func TestAVLTreeSerialize(t *testing.T) {
	tree := NewAVLTree("4", "2", "6", "1", "3")
	copied := NewAVLTree()
	copied.Deserialize(tree.Serialize())
	assert.Equal(t, tree.PreorderString(), copied.PreorderString())
	assert.Equal(t, 5, copied.Size())
}

func TestAVLTreeDeserializeBroken(t *testing.T) {
	tree := NewAVLTree()
	tree.Deserialize("1 2 3")
	assert.Equal(t, "[2, 1, 3]", tree.PreorderString())

	tree.Deserialize("2 3 1")
	assert.Equal(t, 3, tree.Size())
	assert.Equal(t, "[1, 2, 3]", tree.String())
}
