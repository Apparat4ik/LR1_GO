package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type FLNode[T comparable] struct {
	key  T
	next *FLNode[T]
}

type ForwardList[T comparable] struct {
	head *FLNode[T]
	size int
}

func NewForwardList[T comparable]() *ForwardList[T] {
	return &ForwardList[T]{head: nil, size: 0}
}

func (fl *ForwardList[T]) destroyList() {
	current := fl.head
	for current != nil {
		next := current.next
		current = nil
		current = next
	}
	fl.size = 0
}

func FGET[T comparable](fl *ForwardList[T], key T) *FLNode[T] {
	target := fl.head
	for target != nil && target.key != key {
		target = target.next
	}
	return target
}

func FGET_index[T comparable](fl *ForwardList[T], index int) *FLNode[T] {
	if index >= fl.size || index < 0 {
		panic("forward list index out of bounds")
	}
	ptr := fl.head
	for i := 0; i < index; i++ {
		ptr = ptr.next
	}
	return ptr
}

func FGET_key[T comparable](fl *ForwardList[T], index int) T {
	node := FGET_index(fl, index)
	return node.key
}

func FPUSH_next[T comparable](fl *ForwardList[T], index int, key T) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(r)
		}
	}()

	ptr := FGET_index(fl, index)
	newNode := &FLNode[T]{key: key, next: ptr.next}
	ptr.next = newNode
	fl.size++
}

func FPUSH_prev[T comparable](fl *ForwardList[T], index int, key T) {
	if index == 0 {
		FPUSH_front(fl, key)
		return
	}

	nextNode := fl.head
	var prevNode *FLNode[T]
	for i := 0; i < index; i++ {
		prevNode = nextNode
		nextNode = nextNode.next
	}
	newNode := &FLNode[T]{key: key, next: nextNode}
	prevNode.next = newNode
	fl.size++
}

func FPUSH_front[T comparable](fl *ForwardList[T], key T) {
	newNode := &FLNode[T]{key: key, next: fl.head}
	fl.head = newNode
	fl.size++
}

func FPUSH_back[T comparable](fl *ForwardList[T], key T) {
	if fl.head == nil {
		fl.head = &FLNode[T]{key: key, next: nil}
		fl.size++
		return
	}
	ptr := fl.head
	for ptr.next != nil {
		ptr = ptr.next
	}
	ptr.next = &FLNode[T]{key: key, next: nil}
	fl.size++
}

func FDEL_next[T comparable](fl *ForwardList[T], index int) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(r)
		}
	}()

	ptr := FGET_index(fl, index)
	if ptr.next == nil {
		return
	}
	deleteNode := ptr.next
	ptr.next = deleteNode.next
	deleteNode = nil
	fl.size--
}

func FDEL_prev[T comparable](fl *ForwardList[T], index int) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(r)
		}
	}()

	if index == 0 {
		return
	}

	nextNode := fl.head
	var prevNode *FLNode[T]
	for i := 0; i < index; i++ {
		prevNode = nextNode
		nextNode = nextNode.next
	}
	prevNode.next = nextNode.next
	fl.size--
	nextNode = nil
}

func FDEL_front[T comparable](fl *ForwardList[T]) {
	if fl.head == nil {
		return
	}
	fl.head = fl.head.next
	fl.size--
}

func FDEL_back[T comparable](fl *ForwardList[T]) {
	if fl.head == nil {
		return
	}
	if fl.head.next == nil {
		fl.head = nil
		fl.size--
		return
	}

	ptr := fl.head
	for ptr.next.next != nil {
		ptr = ptr.next
	}
	ptr.next = nil
	fl.size--
}

func FDEL_val[T comparable](fl *ForwardList[T], key T) {
	if fl.head == nil {
		return
	}
	if fl.head.key == key {
		FDEL_front(fl)
		return
	}

	delNode := fl.head
	var prevNode *FLNode[T]
	for delNode != nil && delNode.key != key {
		prevNode = delNode
		delNode = delNode.next
	}
	if delNode == nil {
		return
	}
	prevNode.next = delNode.next
	delNode = nil
	fl.size--
}

func PRINT_FLIST[T comparable](fl *ForwardList[T]) {
	ptr := fl.head
	for ptr != nil {
		fmt.Print(ptr.key, " ")
		ptr = ptr.next
	}
	fmt.Println()
}

func flistWriteFile[T comparable](fl *ForwardList[T], filename string) {
	file, err := os.Create(filename)
	if err != nil {
		return
	}
	defer file.Close()

	file.WriteString(strconv.Itoa(fl.size) + " ")
	current := fl.head
	for current != nil {
		file.WriteString(fmt.Sprint(current.key) + " ")
		current = current.next
	}
}

func flistReadFile[T comparable](fl *ForwardList[T], filename string) {
	fl.destroyList()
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
		FPUSH_back(fl, data)
	}
}
