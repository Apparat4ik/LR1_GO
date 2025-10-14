package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type QNode[T comparable] struct {
	key  T
	next *QNode[T]
}

type MyQueue[T comparable] struct {
	head *QNode[T]
	tail *QNode[T]
	size int
}

func NewMyQueue[T comparable]() *MyQueue[T] {
	return &MyQueue[T]{head: nil, tail: nil, size: 0}
}

func (q *MyQueue[T]) destroyQueue() {
	current := q.head
	for current != nil {
		next := current.next
		current = nil
		current = next
	}
	q.size = 0
}

func QPUSH[T comparable](q *MyQueue[T], key T) {
	newNode := &QNode[T]{key: key}
	if q.head == nil {
		q.head = newNode
		q.tail = q.head
	} else {
		q.tail.next = newNode
		q.tail = newNode
	}
	q.size++
}

func QPOP[T comparable](q *MyQueue[T]) {
	if q.head == nil {
		return
	}
	q.head = q.head.next
	if q.head == nil {
		q.tail = nil
	}
	q.size--
}

func PRINT_QUEUE[T comparable](q *MyQueue[T]) {
	ptr := q.head
	for ptr != nil {
		fmt.Print(ptr.key, " ")
		ptr = ptr.next
	}
	fmt.Println()
}

func get_head[T comparable](q *MyQueue[T]) *QNode[T] {
	return q.head
}

func QEMPTY[T comparable](q *MyQueue[T]) bool {
	return q.head == nil
}

func get_tail[T comparable](q *MyQueue[T]) *QNode[T] {
	return q.tail
}

func queueWriteFile[T comparable](q *MyQueue[T], filename string) {
	file, err := os.Create(filename)
	if err != nil {
		return
	}
	defer file.Close()

	file.WriteString(strconv.Itoa(q.size) + " ")
	current := q.head
	for current != nil {
		file.WriteString(fmt.Sprint(current.key) + " ")
		current = current.next
	}
}

func queueReadFile[T comparable](q *MyQueue[T], filename string) {
	q.destroyQueue()
	if isFileEmpty(filename) {
		return
	}

	content, err := os.ReadFile(filename)
	if err != nil {
		return
	}

	fields := strings.Fields(string(content))
	if len(fields) == 0 {
		return
	}

	listsize, _ := strconv.Atoi(fields[0])
	for i := 1; i <= listsize && i < len(fields); i++ {
		var data T
		fmt.Sscan(fields[i], &data)
		QPUSH(q, data)
	}
}
