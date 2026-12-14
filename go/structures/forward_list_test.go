package structures

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestForwardListEmpty(t *testing.T) {
	l := NewForwardList()
	assert.True(t, l.Empty())
	_, err := l.Front()
	assert.Error(t, err)
	_, err = l.Back()
	assert.Error(t, err)
	assert.Error(t, l.PopFront())
	assert.Error(t, l.PopBack())
}

func TestForwardListPush(t *testing.T) {
	l := NewForwardList()
	l.PushFront("b")
	l.PushFront("a")
	l.PushBack("c")
	assert.Equal(t, "[a, b, c]", l.String())
	front, _ := l.Front()
	back, _ := l.Back()
	assert.Equal(t, "a", front)
	assert.Equal(t, "c", back)
}

func TestForwardListInsert(t *testing.T) {
	l := NewForwardList("b", "d")
	assert.NoError(t, l.InsertBefore("b", "a"))
	assert.NoError(t, l.InsertBefore("d", "c"))
	assert.NoError(t, l.InsertAfter("d", "e"))
	assert.Equal(t, "[a, b, c, d, e]", l.String())
	assert.Error(t, l.InsertBefore("x", "y"))
	assert.Error(t, l.InsertAfter("x", "y"))
	assert.Error(t, NewForwardList().InsertBefore("x", "y"))
}

func TestForwardListPop(t *testing.T) {
	l := NewForwardList("a", "b", "c")
	assert.NoError(t, l.PopFront())
	assert.NoError(t, l.PopBack())
	assert.Equal(t, "[b]", l.String())
	assert.NoError(t, l.PopBack())
	assert.True(t, l.Empty())
	l.PushBack("x")
	assert.NoError(t, l.PopFront())
	assert.True(t, l.Empty())
}

func TestForwardListRemoveBefore(t *testing.T) {
	l := NewForwardList("a", "b", "c", "d")
	assert.NoError(t, l.RemoveBefore("b"))
	assert.NoError(t, l.RemoveBefore("d"))
	assert.Equal(t, "[b, d]", l.String())
	assert.Error(t, l.RemoveBefore("b"))
	assert.Error(t, l.RemoveBefore("x"))
	assert.Error(t, NewForwardList().RemoveBefore("x"))
}

func TestForwardListRemoveAfter(t *testing.T) {
	l := NewForwardList("a", "b", "c")
	assert.NoError(t, l.RemoveAfter("a"))
	assert.NoError(t, l.RemoveAfter("a"))
	back, _ := l.Back()
	assert.Equal(t, "a", back)
	assert.Error(t, l.RemoveAfter("a"))
	assert.Error(t, l.RemoveAfter("x"))
}

func TestForwardListRemoveValue(t *testing.T) {
	l := NewForwardList("a", "b", "c", "d")
	assert.NoError(t, l.RemoveValue("a"))
	assert.NoError(t, l.RemoveValue("c"))
	assert.NoError(t, l.RemoveValue("d"))
	assert.Equal(t, "[b]", l.String())
	back, _ := l.Back()
	assert.Equal(t, "b", back)
	assert.Error(t, l.RemoveValue("x"))
	assert.Error(t, NewForwardList().RemoveValue("x"))
}

func TestForwardListFindClearType(t *testing.T) {
	l := NewForwardList("a", "b")
	assert.True(t, l.Find("b"))
	assert.False(t, l.Find("x"))
	assert.Equal(t, 2, l.Size())
	assert.Equal(t, byte('F'), l.Type())
	l.Clear()
	assert.True(t, l.Empty())
}

func TestForwardListReverse(t *testing.T) {
	assert.Equal(t, "[c, b, a]", NewForwardList("a", "b", "c").ReverseString())
}

func TestForwardListSerialize(t *testing.T) {
	l := NewForwardList("a b", "c")
	copied := NewForwardList("old")
	copied.Deserialize(l.Serialize())
	assert.Equal(t, "[a b, c]", copied.String())
}
