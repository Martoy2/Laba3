package structures

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestArrayConstructors(t *testing.T) {
	assert.Equal(t, 0, NewArray().Size())

	filled := NewArrayN(2, "x")
	value, _ := filled.Get(1)
	assert.Equal(t, "x", value)

	a := NewArray("a", "b")
	assert.Equal(t, 2, a.Size())
	assert.Equal(t, 2, a.Cap())
}

func TestArrayPushBackGrows(t *testing.T) {
	a := NewArray()
	for i := 0; i < 10; i++ {
		a.PushBack("x")
	}
	assert.Equal(t, 10, a.Size())
	assert.GreaterOrEqual(t, a.Cap(), 10)
}

func TestArrayInsert(t *testing.T) {
	a := NewArray("a", "c")
	assert.NoError(t, a.Insert(1, "b"))
	assert.NoError(t, a.Insert(0, "start"))
	assert.NoError(t, a.Insert(4, "end"))
	assert.Equal(t, "[start, a, b, c, end]", a.String())
	assert.Error(t, a.Insert(10, "x"))
	assert.Error(t, a.Insert(-1, "x"))
}

func TestArraySetGetRemove(t *testing.T) {
	a := NewArray("a", "b", "c")
	assert.NoError(t, a.Set(1, "z"))
	value, err := a.Get(1)
	assert.NoError(t, err)
	assert.Equal(t, "z", value)

	assert.NoError(t, a.Remove(0))
	assert.Equal(t, "[z, c]", a.String())

	_, err = a.Get(5)
	assert.Error(t, err)
	assert.Error(t, a.Set(5, "x"))
	assert.Error(t, a.Remove(5))
}

func TestArrayClearAndType(t *testing.T) {
	a := NewArray("a", "b")
	a.Clear()
	assert.Equal(t, 0, a.Size())
	assert.Equal(t, byte('M'), a.Type())
}

func TestArraySerialize(t *testing.T) {
	a := NewArray("hello world", "", "x")
	copied := NewArray("old")
	copied.Deserialize(a.Serialize())
	assert.Equal(t, 3, copied.Size())
	first, _ := copied.Get(0)
	second, _ := copied.Get(1)
	assert.Equal(t, "hello world", first)
	assert.Equal(t, "", second)
}
