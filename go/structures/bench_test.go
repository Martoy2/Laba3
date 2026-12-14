package structures

import (
	"bytes"
	"strconv"
	"testing"
)

// n строк "0", "1", ... — общие входные данные для всех замеров
func keys(n int) []string {
	result := make([]string, n)
	for i := range result {
		result[i] = strconv.Itoa(i)
	}
	return result
}

const benchSize = 10000

func BenchmarkArrayPushBack(b *testing.B) {
	values := keys(benchSize)
	for i := 0; i < b.N; i++ {
		a := NewArray()
		for _, v := range values {
			a.PushBack(v)
		}
	}
}

func BenchmarkArrayGet(b *testing.B) {
	a := NewArray(keys(benchSize)...)
	for i := 0; i < b.N; i++ {
		_, _ = a.Get(i % benchSize)
	}
}

func BenchmarkArrayInsertFront(b *testing.B) {
	values := keys(1000)
	for i := 0; i < b.N; i++ {
		a := NewArray()
		for _, v := range values {
			_ = a.Insert(0, v)
		}
	}
}

func BenchmarkForwardListPushBack(b *testing.B) {
	values := keys(benchSize)
	for i := 0; i < b.N; i++ {
		l := NewForwardList()
		for _, v := range values {
			l.PushBack(v)
		}
	}
}

func BenchmarkForwardListFind(b *testing.B) {
	l := NewForwardList(keys(benchSize)...)
	last := strconv.Itoa(benchSize - 1)
	for i := 0; i < b.N; i++ {
		l.Find(last)
	}
}

func BenchmarkDoublyListPushPopBack(b *testing.B) {
	values := keys(benchSize)
	for i := 0; i < b.N; i++ {
		l := NewDoublyList()
		for _, v := range values {
			l.PushBack(v)
		}
		for !l.Empty() {
			_ = l.PopBack()
		}
	}
}

func BenchmarkStackPushPop(b *testing.B) {
	values := keys(benchSize)
	for i := 0; i < b.N; i++ {
		s := NewStack()
		for _, v := range values {
			s.Push(v)
		}
		for !s.Empty() {
			_, _ = s.Pop()
		}
	}
}

func BenchmarkQueuePushPop(b *testing.B) {
	values := keys(benchSize)
	for i := 0; i < b.N; i++ {
		q := NewQueue()
		for _, v := range values {
			q.Push(v)
		}
		for !q.Empty() {
			_, _ = q.Pop()
		}
	}
}

func BenchmarkAVLTreeInsert(b *testing.B) {
	values := keys(benchSize)
	for i := 0; i < b.N; i++ {
		NewAVLTree(values...)
	}
}

func BenchmarkAVLTreeFind(b *testing.B) {
	values := keys(benchSize)
	tree := NewAVLTree(values...)
	for i := 0; i < b.N; i++ {
		tree.Find(values[i%benchSize])
	}
}

func BenchmarkHashTableInsertLinear(b *testing.B) {
	values := keys(benchSize)
	for i := 0; i < b.N; i++ {
		table := NewHashTable[int](Linear, 11, 0.7)
		for _, v := range values {
			table.Insert(v, 1)
		}
	}
}

func BenchmarkHashTableInsertDouble(b *testing.B) {
	values := keys(benchSize)
	for i := 0; i < b.N; i++ {
		table := NewHashTable[int](Double, 11, 0.7)
		for _, v := range values {
			table.Insert(v, 1)
		}
	}
}

func BenchmarkHashTableFind(b *testing.B) {
	values := keys(benchSize)
	table := NewHashTable[int](Double, 11, 0.7)
	for _, v := range values {
		table.Insert(v, 1)
	}
	for i := 0; i < b.N; i++ {
		table.Find(values[i%benchSize])
	}
}

func BenchmarkHashSetAdd(b *testing.B) {
	values := keys(benchSize)
	for i := 0; i < b.N; i++ {
		NewHashSet(values...)
	}
}

func BenchmarkSerializeText(b *testing.B) {
	a := NewArray(keys(benchSize)...)
	for i := 0; i < b.N; i++ {
		NewArray().Deserialize(a.Serialize())
	}
}

func BenchmarkSerializeBinary(b *testing.B) {
	a := NewArray(keys(benchSize)...)
	for i := 0; i < b.N; i++ {
		var buffer bytes.Buffer
		_ = SaveBinary(&buffer, a)
		_ = LoadBinary(&buffer, NewArray())
	}
}
