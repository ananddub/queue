package service

import (
	"errors"
	"sync"
)

type Queue interface {
	Enqueue(item ProcessItem) error
	Dequeue() (ProcessItem, error)
	Peek() (ProcessItem, error)
	IsEmpty() bool
	Size() int
}

type ProcessItem struct {
	Value       string
	Retry       int
	IsCompleted bool
	IsFailed    bool
}

type queueImpl struct {
	items []ProcessItem
	lock  sync.Mutex
}

func NewQueue() Queue {
	return &queueImpl{
		items: make([]ProcessItem, 0),
	}
}

func (q *queueImpl) Enqueue(item ProcessItem) error {
	q.lock.Lock()
	defer q.lock.Unlock()
	q.items = append(q.items, item)
	return nil
}

func (q *queueImpl) Dequeue() (ProcessItem, error) {
	q.lock.Lock()
	defer q.lock.Unlock()
	if len(q.items) == 0 {
		return ProcessItem{}, errors.New("queue is empty")
	}
	item := q.items[0]
	q.items = q.items[1:]
	return item, nil
}

func (q *queueImpl) Peek() (ProcessItem, error) {
	q.lock.Lock()
	defer q.lock.Unlock()
	if len(q.items) == 0 {
		return ProcessItem{}, errors.New("queue is empty")
	}
	return q.items[0], nil
}

func (q *queueImpl) IsEmpty() bool {
	q.lock.Lock()
	defer q.lock.Unlock()
	return len(q.items) == 0
}

func (q *queueImpl) Size() int {
	q.lock.Lock()
	defer q.lock.Unlock()
	return len(q.items)
}
