package structures

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func roundTrip(t *testing.T, original, loaded Container) {
	var buffer bytes.Buffer
	require.NoError(t, SaveBinary(&buffer, original))
	require.NoError(t, LoadBinary(&buffer, loaded))
}

func TestBinaryFormat(t *testing.T) {
	var buffer bytes.Buffer
	require.NoError(t, SaveBinary(&buffer, NewArray("ab")))
	expected := []byte{'M', 1, 0, 0, 0, 2, 0, 0, 0, 'a', 'b'}
	assert.Equal(t, expected, buffer.Bytes())
}

func TestBinaryAllContainers(t *testing.T) {
	array := NewArray()
	roundTrip(t, NewArray("hello world", "", "x"), array)
	assert.Equal(t, "[hello world, , x]", array.String())

	forward := NewForwardList()
	roundTrip(t, NewForwardList("a", "b c"), forward)
	assert.Equal(t, "[a, b c]", forward.String())

	doubly := NewDoublyList()
	roundTrip(t, NewDoublyList("a", "b"), doubly)
	assert.Equal(t, "[a, b]", doubly.String())

	stack := NewStack()
	roundTrip(t, NewStack("a", "b"), stack)
	assert.Equal(t, "[b, a]", stack.String())

	queue := NewQueue()
	roundTrip(t, NewQueue("a", "b"), queue)
	assert.Equal(t, "[a, b]", queue.String())

	original := NewAVLTree("4", "2", "6", "1")
	tree := NewAVLTree()
	roundTrip(t, original, tree)
	assert.Equal(t, original.PreorderString(), tree.PreorderString())

	set := NewHashSet()
	roundTrip(t, NewHashSet("a", "b"), set)
	assert.True(t, set.Contains("b"))

	empty := NewArray("old")
	roundTrip(t, NewArray(), empty)
	assert.Equal(t, 0, empty.Size())
}

func TestBinaryErrors(t *testing.T) {
	var buffer bytes.Buffer
	require.NoError(t, SaveBinary(&buffer, NewArray("hello")))
	data := buffer.Bytes()

	assert.Error(t, LoadBinary(bytes.NewReader(data), NewStack()))
	assert.Error(t, LoadBinary(bytes.NewReader(nil), NewArray()))
	assert.Error(t, LoadBinary(bytes.NewReader(data[:3]), NewArray()))
	assert.Error(t, LoadBinary(bytes.NewReader(data[:7]), NewArray()))
	assert.Error(t, LoadBinary(bytes.NewReader(data[:len(data)-2]), NewArray()))
}
