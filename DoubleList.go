package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type DLNode[T comparable] struct {
	key   T
	left  *DLNode[T]
	right *DLNode[T]
}

type DoubleList[T comparable] struct {
	head *DLNode[T]
	tail *DLNode[T]
	size int
}

func NewDoubleList[T comparable]() *DoubleList[T] {
	return &DoubleList[T]{head: nil, tail: nil, size: 0}
}

func (dl *DoubleList[T]) destroyList() {
	current := dl.head
	for current != nil {
		next := current.right
		current = nil
		current = next
	}
	dl.size = 0
}

func sizeCheck[T comparable](dl *DoubleList[T]) {
	if dl.size == 2 {
		dl.tail = dl.head.right
	}
	if dl.size == 1 {
		dl.tail = dl.head
	}
}

func LGET[T comparable](dl *DoubleList[T], key T) *DLNode[T] {
	target := dl.head
	for target != nil && target.key != key {
		target = target.right
	}
	return target
}

func LGET_index[T comparable](dl *DoubleList[T], index int) *DLNode[T] {
	if index < 0 || index >= dl.size {
		panic("double list index out of bounds")
	}

	var ptr *DLNode[T]
	if index > dl.size/2 {
		ptr = dl.tail
		for i := dl.size - 1; i > index; i-- {
			ptr = ptr.left
		}
	} else {
		ptr = dl.head
		for i := 0; i < index; i++ {
			ptr = ptr.right
		}
	}
	return ptr
}

func LGET_key[T comparable](dl *DoubleList[T], index int) T {
	node := LGET_index(dl, index)
	return node.key
}

func LPUSH_next[T comparable](dl *DoubleList[T], index int, key T) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(r)
		}
	}()

	ptr := LGET_index(dl, index)
	newNode := &DLNode[T]{key: key}
	newNode.right = ptr.right
	if ptr.right != nil {
		ptr.right.left = newNode
	}
	ptr.right = newNode
	newNode.left = ptr
	dl.size++
	sizeCheck(dl)
}

func LPUSH_prev[T comparable](dl *DoubleList[T], index int, key T) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(r)
		}
	}()

	ptr := LGET_index(dl, index)
	newNode := &DLNode[T]{key: key}
	newNode.right = ptr
	newNode.left = ptr.left
	if ptr.left != nil {
		ptr.left.right = newNode
	}
	ptr.left = newNode
	dl.size++
	sizeCheck(dl)
}

func LPUSH_front[T comparable](dl *DoubleList[T], key T) {
	newNode := &DLNode[T]{key: key}
	newNode.right = dl.head
	if dl.head != nil {
		dl.head.left = newNode
	}
	dl.head = newNode
	dl.size++
	sizeCheck(dl)
}

func LPUSH_back[T comparable](dl *DoubleList[T], key T) {
	newNode := &DLNode[T]{key: key}
	if dl.head == nil {
		dl.head = newNode
		dl.tail = dl.head
		dl.size++
		return
	}

	newNode.left = dl.tail
	dl.tail.right = newNode
	dl.tail = newNode
	dl.size++
	sizeCheck(dl)
}

func LDEL_next[T comparable](dl *DoubleList[T], index int) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(r)
		}
	}()

	ptr := LGET_index(dl, index)
	if ptr.right == nil {
		return
	}
	deleteNode := ptr.right
	ptr.right = deleteNode.right
	if deleteNode.right != nil {
		deleteNode.right.left = ptr
	}
	deleteNode = nil
	dl.size--
	sizeCheck(dl)
}

func LDEL_prev[T comparable](dl *DoubleList[T], index int) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(r)
		}
	}()

	ptr := LGET_index(dl, index)
	if ptr.left == nil {
		return
	}
	deleteNode := ptr.left
	deleteNode.left.right = ptr
	ptr.left = deleteNode.left
	deleteNode = nil
	dl.size--
	sizeCheck(dl)
}

func LDEL_front[T comparable](dl *DoubleList[T]) {
	if dl.head == nil {
		return
	}
	dl.head = dl.head.right
	if dl.head != nil {
		dl.head.left = nil
	}
	dl.size--
	sizeCheck(dl)
}

func LDEL_back[T comparable](dl *DoubleList[T]) {
	if dl.tail == nil {
		return
	}
	dl.tail = dl.tail.left
	if dl.tail != nil {
		dl.tail.right = nil
	}
	dl.size--
	sizeCheck(dl)
}

func LDEL_val[T comparable](dl *DoubleList[T], key T) {
	deleteNode := dl.head
	for deleteNode != nil && deleteNode.key != key {
		deleteNode = deleteNode.right
	}
	if deleteNode == nil {
		return
	}
	if deleteNode.left != nil {
		deleteNode.left.right = deleteNode.right
	}
	if deleteNode.right != nil {
		deleteNode.right.left = deleteNode.left
	}
	if deleteNode == dl.head {
		dl.head = deleteNode.right
	}
	if deleteNode == dl.tail {
		dl.tail = deleteNode.left
	}
	deleteNode = nil
	dl.size--
	sizeCheck(dl)
}

func PRINT_DLIST[T comparable](dl *DoubleList[T]) {
	ptr := dl.head
	for ptr != nil {
		fmt.Print(ptr.key, " ")
		ptr = ptr.right
	}
	fmt.Println()
}

func PRINT_reverse_dl[T comparable](dl *DoubleList[T]) {
	ptr := dl.tail
	for ptr != nil {
		fmt.Print(ptr.key, " ")
		ptr = ptr.left
	}
	fmt.Println()
}

func dlistWriteFile[T comparable](dl *DoubleList[T], filename string) {
	file, err := os.Create(filename)
	if err != nil {
		return
	}
	defer file.Close()

	file.WriteString(strconv.Itoa(dl.size) + " ")
	current := dl.head
	for current != nil {
		file.WriteString(fmt.Sprint(current.key) + " ")
		current = current.right
	}
}

func dlistReadFile[T comparable](dl *DoubleList[T], filename string) {
	dl.destroyList()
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
		LPUSH_back(dl, data)
	}
}
