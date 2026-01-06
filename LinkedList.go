package main

import "errors"


type Node struct {
	value int
	next *Node
}


type LinkedList struct {
	first *Node
	last  *Node
	size  int
}

func (l *LinkedList) isEmpty() bool {
	return l.first == nil
}

func (l *LinkedList) AddLast(item int) {
	node := &Node{value: item}

	if l.isEmpty() {
		l.first = node
		l.last = node

	} else {
		l.last.next = node
		l.last = node
	}
	l.size++
}

func (l *LinkedList) AddFirst(item int) {
	node := &Node{value: item}

	if l.isEmpty() {
		l.first = node
		l.last = node
	} else {
		node.next = l.first
		l.first = node
	}
	l.size++
}

func (l *LinkedList) IndexOf(item int) int {
	index := 0
	current := l.first

	for current != nil {
		if current.value == item {
			return index
		}
		current = current.next
		index++
	}
	return -1
}

func (l *LinkedList) Contains(item int) bool {
	return l.IndexOf(item) != -1
}

func (l *LinkedList) RemoveFirst() error {
	if l.isEmpty() {
		return errors.New("list is empty")
	}

	if l.first == l.last {
		l.first = nil
		l.last = nil
	} else {
		second := l.first.next
		l.first.next = nil
		l.first = second
	}
	l.size--
	return nil
}

func (l *LinkedList) getPrevious(node *Node) *Node {
	current := l.first
	for current != nil {
		if current.next == node {
			return current
		}
		current = current.next
	}
	return nil
}

func (l *LinkedList) RemoveLast() error {
	if l.isEmpty() {
		return errors.New("list is empty")
	}

	if l.first == l.last {
		l.first = nil
		l.last = nil
	} else {
		prev := l.getPrevious(l.last)
		l.last = prev
		l.last.next = nil
	}
	l.size--
	return nil
}

func (l *LinkedList) Size() int {
	return l.size
}

func (l *LinkedList) ToArray() []int {
	array := make([]int, l.size)
	index := 0
	current := l.first

	for current != nil {
		array[index] = current.value
		index++
		current = current.next
	}
	return array
}

func (l *LinkedList) Reverse() {
	if l.isEmpty() || l.first == l.last {
		return
	}

	previous := l.first
	current := l.first.next

	l.last = l.first
	l.last.next = nil

	for current != nil {
		next := current.next
		current.next = previous
		previous = current
		current = next
	}
	l.first = previous
}

func (l *LinkedList) GetKthFromTheEnd(k int) (int, error) {
	if k <= 0 || l.isEmpty() {
		return 0, errors.New("invalid argument")
	}

	a := l.first
	b := l.first

	for i := 0; i < k-1; i++ {
		b = b.next
		if b == nil {
			return 0, errors.New("k is larger than the list size")
		}
	}

	for b != l.last {
		a = a.next
		b = b.next
	}
	return a.value, nil
}