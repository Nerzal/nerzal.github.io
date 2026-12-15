// Package lrucache is the reference solution for exercise 013: a hash map plus a doubly linked list.
package lrucache

import "container/list"

type entry struct {
	key, value int
}

// Cache keeps at most capacity entries and evicts the least recently used one.
type Cache struct {
	capacity int
	// order runs from most recently used (front) to least recently used (back).
	order *list.List
	items map[int]*list.Element
}

// New returns an empty cache. capacity must be at least 1.
func New(capacity int) *Cache {
	return &Cache{capacity: capacity, order: list.New(), items: make(map[int]*list.Element, capacity)}
}

// Get returns the value for key and marks the key as most recently used.
func (cache *Cache) Get(key int) (int, bool) {
	element, ok := cache.items[key]
	if !ok {
		return 0, false
	}
	cache.order.MoveToFront(element)
	return element.Value.(entry).value, true
}

// Put stores the value, marks the key as most recently used and evicts the oldest key when the cache is full.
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
