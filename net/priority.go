// Package net - Priority queue for message handling
package net

import (
	"container/heap"
	"sync"
)

// PriorityQueue implements a priority queue for messages
type PriorityQueue struct {
	items []*priorityItem
	mu    sync.RWMutex
}

type priorityItem struct {
	message  *Message
	priority int
	index    int
}

// NewPriorityQueue creates a new priority queue
func NewPriorityQueue() *PriorityQueue {
	pq := &PriorityQueue{
		items: make([]*priorityItem, 0),
	}
	heap.Init(pq)
	return pq
}

// Len returns queue length
func (pq *PriorityQueue) Len() int {
	return len(pq.items)
}

// Less compares priorities (higher priority first)
func (pq *PriorityQueue) Less(i, j int) bool {
	return pq.items[i].priority > pq.items[j].priority
}

// Swap swaps elements
func (pq *PriorityQueue) Swap(i, j int) {
	pq.items[i], pq.items[j] = pq.items[j], pq.items[i]
	pq.items[i].index = i
	pq.items[j].index = j
}

// Push adds an item
func (pq *PriorityQueue) Push(x interface{}) {
	n := len(pq.items)
	item := x.(*priorityItem)
	item.index = n
	pq.items = append(pq.items, item)
}

// Pop removes and returns highest priority item
func (pq *PriorityQueue) Pop() interface{} {
	old := pq.items
	n := len(old)
	item := old[n-1]
	old[n-1] = nil
	item.index = -1
	pq.items = old[0 : n-1]
	return item
}

// Enqueue adds a message with given priority
func (pq *PriorityQueue) Enqueue(msg *Message, priority int) {
	pq.mu.Lock()
	defer pq.mu.Unlock()

	item := &priorityItem{
		message:  msg,
		priority: priority,
	}
	heap.Push(pq, item)
}

// EnqueueWithDefault adds a message using its kind's default priority
func (pq *PriorityQueue) EnqueueWithDefault(msg *Message) {
	info := GetKindInfo(msg.Kind)
	priority := info.Priority
	pq.Enqueue(msg, priority)
}

// Dequeue removes and returns the highest priority message
func (pq *PriorityQueue) Dequeue() *Message {
	pq.mu.Lock()
	defer pq.mu.Unlock()

	if pq.Len() == 0 {
		return nil
	}

	item := heap.Pop(pq).(*priorityItem)
	return item.message
}

// Peek returns the highest priority message without removing
func (pq *PriorityQueue) Peek() *Message {
	pq.mu.RLock()
	defer pq.mu.RUnlock()

	if pq.Len() == 0 {
		return nil
	}
	return pq.items[0].message
}

// IsEmpty checks if queue is empty
func (pq *PriorityQueue) IsEmpty() bool {
	pq.mu.RLock()
	defer pq.mu.RUnlock()
	return len(pq.items) == 0
}

// Size returns queue size
func (pq *PriorityQueue) Size() int {
	pq.mu.RLock()
	defer pq.mu.RUnlock()
	return len(pq.items)
}

// Clear empties the queue
func (pq *PriorityQueue) Clear() {
	pq.mu.Lock()
	defer pq.mu.Unlock()
	pq.items = make([]*priorityItem, 0)
}

// DrainAll removes and returns all messages in priority order
func (pq *PriorityQueue) DrainAll() []*Message {
	pq.mu.Lock()
	defer pq.mu.Unlock()

	result := make([]*Message, 0, pq.Len())
	for pq.Len() > 0 {
		item := heap.Pop(pq).(*priorityItem)
		result = append(result, item.message)
	}
	return result
}
