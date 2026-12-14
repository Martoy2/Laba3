package structures

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDoublyListEmpty(t *testing.T) {
	l := NewDoublyList()
	assert.True(t, l.Empty())
	_, err := l.Front()
	assert.Error(t, err)
	_, err = l.Back()
	assert.Error(t, err)
	assert.Error(t, l.PopFront())
	assert.Error(t, l.PopBack())
}

func TestDoublyListPush(t *testing.T) {
	l := NewDoublyList()
	l.PushFront("b")
	l.PushFront("a")
	l.PushBack("c")
	assert.Equal(t, "[a, b, c]", l.String())
	front, _ := l.Front()
	back, _ := l.Back()
	assert.Equal(t, "a", front)
	assert.Equal(t, "c", back)

	other := NewDoublyList()
	other.PushBack("x")
	front, _ = other.Front()
	assert.Equal(t, "x", front)
}

func TestDoublyListInsert(t *testing.T) {
	l := NewDoublyList("b", "d")
	assert.NoError(t, l.InsertBefore("b", "a"))
	assert.NoError(t, l.InsertBefore("d", "c"))
	assert.NoError(t, l.InsertAfter("d", "e"))
	assert.NoError(t, l.InsertAfter("a", "a2"))
	assert.Equal(t, "[a, a2, b, c, d, e]", l.String())
	assert.Error(t, l.InsertBefore("x", "y"))
	assert.Error(t, l.InsertAfter("x", "y"))
}

func TestDoublyListPop(t *testing.T) {
	l := NewDoublyList("a", "b", "c")
	assert.NoError(t, l.PopFront())
	assert.NoError(t, l.PopBack())
	assert.Equal(t, "[b]", l.String())
	assert.NoError(t, l.PopBack())
	assert.True(t, l.Empty())
}

func TestDoublyListRemove(t *testing.T) {
	l := NewDoublyList("a", "b", "c", "d", "e")
	assert.NoError(t, l.RemoveBefore("c"))
	assert.NoError(t, l.RemoveAfter("c"))
	assert.NoError(t, l.RemoveValue("a"))
	assert.Equal(t, "[c, e]", l.String())

	assert.Error(t, l.RemoveBefore("c"))
	assert.Error(t, l.RemoveBefore("x"))
	assert.Error(t, l.RemoveAfter("e"))
	assert.Error(t, l.RemoveAfter("x"))
	assert.Error(t, l.RemoveValue("x"))
}

func TestDoublyListFindClearType(t *testing.T) {
	l := NewDoublyList("a", "b")
	assert.True(t, l.Find("a"))
	assert.False(t, l.Find("x"))
	assert.Equal(t, 2, l.Size())
	assert.Equal(t, byte('L'), l.Type())
	l.Clear()
	assert.True(t, l.Empty())
}

func TestDoublyListReverse(t *testing.T) {
	assert.Equal(t, "[c, b, a]", NewDoublyList("a", "b", "c").ReverseString())
}

func TestDoublyListSerialize(t *testing.T) {
	l := NewDoublyList("a b", "c")
	copied := NewDoublyList("old")
	copied.Deserialize(l.Serialize())
	assert.Equal(t, "[a b, c]", copied.String())
}
