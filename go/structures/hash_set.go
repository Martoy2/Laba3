package structures

import "strings"

const initialBuckets = 8

// HashSet — множество строк на хеш-таблице с цепочками: каждая корзина — односвязный список.
type HashSet struct {
	buckets []ForwardList
	sz      int
}

func NewHashSet(values ...string) *HashSet {
	s := &HashSet{buckets: make([]ForwardList, initialBuckets)}
	for _, value := range values {
		s.Add(value)
	}
	return s
}

func hashValue(value string) uint64 { // FNV-1a, O(длины строки)
	var h uint64 = 14695981039346656037
	for i := 0; i < len(value); i++ {
		h ^= uint64(value[i])
		h *= 1099511628211
	}
	return h
}

func (s *HashSet) bucketOf(value string) *ForwardList { // O(1)
	return &s.buckets[hashValue(value)%uint64(len(s.buckets))]
}

func (s *HashSet) rehash(newCount int) { // O(n)
	newBuckets := make([]ForwardList, newCount)
	for i := range s.buckets {
		for cur := s.buckets[i].head; cur != nil; cur = cur.Next {
			newBuckets[hashValue(cur.Value)%uint64(newCount)].PushFront(cur.Value)
		}
	}
	s.buckets = newBuckets
}

func (s *HashSet) Add(value string) bool { // O(1) в среднем
	bucket := s.bucketOf(value)
	if bucket.Find(value) {
		return false
	}

	bucket.PushFront(value)
	s.sz++
	if s.sz*4 > len(s.buckets)*3 {
		s.rehash(len(s.buckets) * 2)
	}
	return true
}

func (s *HashSet) Remove(value string) bool { // O(1) в среднем
	bucket := s.bucketOf(value)
	if !bucket.Find(value) {
		return false
	}

	_ = bucket.RemoveValue(value)
	s.sz--
	return true
}

func (s *HashSet) Contains(value string) bool { // O(1) в среднем
	return s.bucketOf(value).Find(value)
}

// Copy — аналог конструктора копирования из C++.
func (s *HashSet) Copy() *HashSet { // O(n)
	c := &HashSet{buckets: make([]ForwardList, len(s.buckets)), sz: s.sz}
	for i := range s.buckets {
		for cur := s.buckets[i].head; cur != nil; cur = cur.Next {
			c.buckets[i].PushBack(cur.Value)
		}
	}
	return c
}

func (s *HashSet) Size() int { // O(1)
	return s.sz
}

func (s *HashSet) Empty() bool { // O(1)
	return s.sz == 0
}

func (s *HashSet) Clear() { // O(1) - старые корзины соберёт сборщик мусора
	s.buckets = make([]ForwardList, initialBuckets)
	s.sz = 0
}

func (s *HashSet) Type() byte {
	return 'H'
}

func (s *HashSet) Serialize() string { // O(n)
	var b strings.Builder
	for i := range s.buckets {
		for cur := s.buckets[i].head; cur != nil; cur = cur.Next {
			if b.Len() > 0 {
				b.WriteByte(' ')
			}
			b.WriteString(EscapeValue(cur.Value))
		}
	}
	return b.String()
}

func (s *HashSet) Deserialize(line string) { // O(n)
	s.Clear()
	for _, token := range SplitFields(line) {
		s.Add(UnescapeValue(token))
	}
}

func (s *HashSet) String() string { // O(n)
	var b strings.Builder
	first := true
	b.WriteByte('{')
	for i := range s.buckets {
		for cur := s.buckets[i].head; cur != nil; cur = cur.Next {
			if !first {
				b.WriteString(", ")
			}
			b.WriteString(cur.Value)
			first = false
		}
	}
	b.WriteByte('}')
	return b.String()
}
