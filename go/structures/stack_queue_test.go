package structures

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestStack(t *testing.T) {
	s := NewStack("a", "b", "c")
	assert.Equal(t, 3, s.Size())
	top, _ := s.Top()
	assert.Equal(t, "c", top)

	value, err := s.Pop()
	assert.NoError(t, err)
	assert.Equal(t, "c", value)

	assert.Equal(t, byte('S'), s.Type())
	assert.Equal(t, "[b, a]", s.String())

	s.Clear()
	assert.True(t, s.Empty())
	_, err = s.Pop()
	assert.Error(t, err)
	_, err = s.Top()
	assert.Error(t, err)
}

func TestStackSerialize(t *testing.T) {
	s := NewStack("a", "b")
	copied := NewStack()
	copied.Deserialize(s.Serialize())
	value, _ := copied.Pop()
	assert.Equal(t, "b", value)
}

func TestQueue(t *testing.T) {
	q := NewQueue("a", "b", "c")
	assert.Equal(t, 3, q.Size())
	front, _ := q.Front()
	assert.Equal(t, "a", front)

	value, err := q.Pop()
	assert.NoError(t, err)
	assert.Equal(t, "a", value)

	assert.Equal(t, byte('Q'), q.Type())
	assert.Equal(t, "[b, c]", q.String())

	q.Clear()
	assert.True(t, q.Empty())
	_, err = q.Pop()
	assert.Error(t, err)
	_, err = q.Front()
	assert.Error(t, err)
}

func TestQueueSerialize(t *testing.T) {
	q := NewQueue("a", "b")
	copied := NewQueue()
	copied.Deserialize(q.Serialize())
	value, _ := copied.Pop()
	assert.Equal(t, "a", value)
}
