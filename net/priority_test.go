// Package net - Tests for priority queue
package net

import (
	"testing"
)

func TestPriorityQueue(t *testing.T) {
	t.Run("EnqueueDequeue", func(t *testing.T) {
		pq := NewPriorityQueue()

		msg1 := &Message{ID: "msg1", Kind: KindEvent}
		msg2 := &Message{ID: "msg2", Kind: KindAlert}
		msg3 := &Message{ID: "msg3", Kind: KindCommand}

		pq.Enqueue(msg1, 50)
		pq.Enqueue(msg2, 100)
		pq.Enqueue(msg3, 75)

		// Should dequeue in priority order
		first := pq.Dequeue()
		if first.ID != "msg2" {
			t.Errorf("expected msg2 (highest priority), got %s", first.ID)
		}

		second := pq.Dequeue()
		if second.ID != "msg3" {
			t.Errorf("expected msg3 (second priority), got %s", second.ID)
		}

		third := pq.Dequeue()
		if third.ID != "msg1" {
			t.Errorf("expected msg1 (lowest priority), got %s", third.ID)
		}
	})

	t.Run("EnqueueWithDefault", func(t *testing.T) {
		pq := NewPriorityQueue()

		alert := &Message{ID: "alert", Kind: KindAlert}
		event := &Message{ID: "event", Kind: KindEvent}

		pq.EnqueueWithDefault(event)
		pq.EnqueueWithDefault(alert)

		// Alert should have higher priority
		first := pq.Dequeue()
		if first.ID != "alert" {
			t.Errorf("expected alert first, got %s", first.ID)
		}
	})

	t.Run("Peek", func(t *testing.T) {
		pq := NewPriorityQueue()

		msg := &Message{ID: "test", Kind: KindQuery}
		pq.Enqueue(msg, 100)

		peeked := pq.Peek()
		if peeked.ID != "test" {
			t.Error("peek should return highest priority without removing")
		}

		// Should still be there
		if pq.Size() != 1 {
			t.Error("peek should not remove item")
		}
	})

	t.Run("IsEmpty", func(t *testing.T) {
		pq := NewPriorityQueue()

		if !pq.IsEmpty() {
			t.Error("new queue should be empty")
		}

		pq.Enqueue(&Message{ID: "test"}, 50)
		if pq.IsEmpty() {
			t.Error("queue should not be empty after enqueue")
		}

		pq.Dequeue()
		if !pq.IsEmpty() {
			t.Error("queue should be empty after dequeue")
		}
	})

	t.Run("Size", func(t *testing.T) {
		pq := NewPriorityQueue()

		if pq.Size() != 0 {
			t.Error("new queue size should be 0")
		}

		pq.Enqueue(&Message{}, 1)
		pq.Enqueue(&Message{}, 2)
		pq.Enqueue(&Message{}, 3)

		if pq.Size() != 3 {
			t.Errorf("expected size 3, got %d", pq.Size())
		}
	})

	t.Run("Clear", func(t *testing.T) {
		pq := NewPriorityQueue()

		pq.Enqueue(&Message{}, 1)
		pq.Enqueue(&Message{}, 2)

		pq.Clear()

		if !pq.IsEmpty() {
			t.Error("queue should be empty after clear")
		}
	})

	t.Run("DrainAll", func(t *testing.T) {
		pq := NewPriorityQueue()

		pq.Enqueue(&Message{ID: "a"}, 10)
		pq.Enqueue(&Message{ID: "b"}, 30)
		pq.Enqueue(&Message{ID: "c"}, 20)

		drained := pq.DrainAll()

		if len(drained) != 3 {
			t.Errorf("expected 3 messages, got %d", len(drained))
		}

		// Should be in priority order
		if drained[0].ID != "b" {
			t.Error("first should be highest priority")
		}

		if !pq.IsEmpty() {
			t.Error("queue should be empty after drain")
		}
	})

	t.Run("DequeueEmpty", func(t *testing.T) {
		pq := NewPriorityQueue()

		msg := pq.Dequeue()
		if msg != nil {
			t.Error("dequeue from empty should return nil")
		}
	})

	t.Run("PeekEmpty", func(t *testing.T) {
		pq := NewPriorityQueue()

		msg := pq.Peek()
		if msg != nil {
			t.Error("peek empty should return nil")
		}
	})
}
