// Package candidate holds a solution written under interview pressure. It fails one test.
package candidate

import "container/list"

type entry struct {
	key, value int
}

// Cache keeps at most capacity entries.
type Cache struct {
	capacity int
	order    *list.List
	items    map[int]*list.Element
}

// New returns an empty cache.
func New(capacity int) *Cache {
	return &Cache{capacity: capacity, order: list.New(), items: make(map[int]*list.Element, capacity)}
}

// Get returns the value for key.
func (cache *Cache) Get(key int) (int, bool) {
	element, ok := cache.items[key]
	if !ok {
		return 0, false
	}
	return element.Value.(entry).value, true
}

// Put stores the value and evicts the oldest key when the cache is full.
func (cache *Cache) Put(key, value int) {
	if element, ok := cache.items[key]; ok {
		element.Value = entry{key, value}
		cache.order.MoveToFront(element)
		return
	}
	cache.items[key] = cache.order.PushFront(entry{key, value})
	if cache.order.Len() > cache.capacity {
		oldest := cache.order.Back()
		cache.order.Remove(oldest)
		delete(cache.items, oldest.Value.(entry).key)
	}
}
