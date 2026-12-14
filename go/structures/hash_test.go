package structures

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHashTableInsertFind(t *testing.T) {
	table := NewHashTable[int](Double, 11, 0.7)
	assert.True(t, table.Insert("a", 1))
	assert.False(t, table.Insert("a", 5))
	require.NotNil(t, table.Find("a"))
	assert.Equal(t, 5, *table.Find("a"))
	assert.Nil(t, table.Find("x"))
	assert.Equal(t, 1, table.Size())
}

func TestHashTableRemove(t *testing.T) {
	table := NewHashTable[int](Linear, 11, 0.7)
	table.Insert("a", 1)
	table.Insert("b", 2)
	assert.True(t, table.Remove("a"))
	assert.False(t, table.Remove("a"))
	assert.Equal(t, 2, *table.Find("b"))
	table.Insert("a", 3)
	assert.Equal(t, 3, *table.Find("a"))
	assert.Equal(t, 2, table.Size())
}

func TestHashTableGrows(t *testing.T) {
	for _, probing := range []Probing{Linear, Double} {
		table := NewHashTable[int](probing, 5, 0.7)
		for i := 0; i < 50; i++ {
			table.Insert("key"+strconv.Itoa(i), i)
		}
		assert.Equal(t, 50, table.Size())
		assert.Greater(t, table.Capacity(), 50)
		assert.LessOrEqual(t, table.LoadFactor(), 0.7)
		for i := 0; i < 50; i++ {
			assert.Equal(t, i, *table.Find("key" + strconv.Itoa(i)))
		}
	}
}

func TestHashTableCapacityIsPrime(t *testing.T) {
	assert.Equal(t, 3, NewHashTable[int](Double, 1, 0.7).Capacity())
	assert.Equal(t, 11, NewHashTable[int](Double, 8, 0.7).Capacity())
}

func TestHashTableProbes(t *testing.T) {
	table := NewHashTable[int](Double, 11, 0.7)
	table.Insert("a", 1)
	assert.Greater(t, table.Probes(), 0)
	table.ResetProbes()
	table.Find("a")
	assert.Equal(t, 1, table.Probes())
}

func TestHashTableFullOfDeleted(t *testing.T) {
	table := NewHashTable[int](Linear, 3, 1.0)
	table.Insert("a", 1)
	table.Insert("b", 2)
	table.Insert("c", 3)
	table.Remove("a")
	table.Remove("b")
	table.Remove("c")
	assert.Nil(t, table.Find("x"))
}

func TestHashSet(t *testing.T) {
	s := NewHashSet("a", "b")
	assert.False(t, s.Add("a"))
	assert.True(t, s.Contains("a"))
	assert.False(t, s.Contains("x"))
	assert.True(t, s.Remove("a"))
	assert.False(t, s.Remove("a"))
	assert.Equal(t, 1, s.Size())
	assert.Equal(t, byte('H'), s.Type())
	assert.Equal(t, "{b}", s.String())

	s.Clear()
	assert.True(t, s.Empty())
}

func TestHashSetRehash(t *testing.T) {
	s := NewHashSet()
	for i := 0; i < 100; i++ {
		s.Add(strconv.Itoa(i))
	}
	assert.Equal(t, 100, s.Size())
	for i := 0; i < 100; i++ {
		assert.True(t, s.Contains(strconv.Itoa(i)))
	}
}

func TestHashSetCopy(t *testing.T) {
	s := NewHashSet("a", "b")
	copied := s.Copy()
	copied.Add("c")
	assert.False(t, s.Contains("c"))
	assert.True(t, copied.Contains("a"))
}

func TestHashSetSerialize(t *testing.T) {
	s := NewHashSet("a", "b c", "d")
	copied := NewHashSet("old")
	copied.Deserialize(s.Serialize())
	assert.Equal(t, 3, copied.Size())
	assert.True(t, copied.Contains("b c"))
	assert.False(t, copied.Contains("old"))
	assert.Contains(t, []string{"{a, d}", "{d, a}"}, NewHashSet("a", "d").String())
}
