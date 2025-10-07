package main

import (
	"fmt"
)

type Node[T comparable] struct {
	key  T
	next *Node[T]
}

type ForwardList[T comparable] struct {
	head *Node[T]
	size int
}

func Get[T comparable](fl *ForwardList[T], key T) *Node[T] {
	target := fl.head
	for target != nil && target.key != key {
		target = target.next
	}
	return target
}

func GetIndex[T comparable](fl *ForwardList[T], index int) *Node[T] {
	ptr := fl.head
	for i := 0; i < index && ptr != nil; i++ {
		ptr = ptr.next
	}
	return ptr
}

func GetKey[T comparable](fl *ForwardList[T], index int) T {
	ptr := GetIndex(fl, index)
	return ptr.key
}

func AddNextNode[T comparable](fl *ForwardList[T], index int, key T) {
	ptr := GetIndex(fl, index)
	newNode := &Node[T]{key: key, next: ptr.next}
	ptr.next = newNode
	fl.size++
}

func AddPrevNode[T comparable](fl *ForwardList[T], index int, key T) {
	if index == 0 {
		// Добавление перед головой
		newNode := &Node[T]{key: key, next: fl.head}
		fl.head = newNode
		fl.size++
	}

	prevNode := GetIndex(fl, index-1)

	newNode := &Node[T]{key: key, next: prevNode.next}
	prevNode.next = newNode
	fl.size++
}

func AddFront[T comparable](fl *ForwardList[T], key T) {
	newNode := &Node[T]{key: key, next: fl.head}
	fl.head = newNode
	fl.size++
}

func AddBack[T comparable](fl *ForwardList[T], key T) {
	newNode := &Node[T]{key: key, next: nil}

	if fl.head == nil {
		fl.head = newNode
	} else {
		ptr := fl.head
		for ptr.next != nil {
			ptr = ptr.next
		}
		ptr.next = newNode
	}
	fl.size++
}

func DeleteNextElem[T comparable](fl *ForwardList[T], index int) {
	ptr := GetIndex(fl, index)

	deleteNode := ptr.next
	ptr.next = deleteNode.next
	fl.size--
}

func DeletePrevElem[T comparable](fl *ForwardList[T], index int) {
	if index == 1 {
		fl.head = fl.head.next
		fl.size--
	}

	prevNode := GetIndex(fl, index-2)

	deleteNode := prevNode.next
	prevNode.next = deleteNode.next
	fl.size--
}

func DeleteFront[T comparable](fl *ForwardList[T]) {
	/*if fl.head == nil {
		return errors.New("list is empty")
	}*/

	fl.head = fl.head.next
	fl.size--
}

func DeleteBack[T comparable](fl *ForwardList[T]) {
	/*if fl.head == nil {
		return errors.New("list is empty")
	}*/

	if fl.head.next == nil {
		fl.head = nil
	} else {
		ptr := fl.head
		for ptr.next.next != nil {
			ptr = ptr.next
		}
		ptr.next = nil
	}
	fl.size--
}

func DeleteVal[T comparable](fl *ForwardList[T], key T) {
	/*if fl.head == nil {
		return errors.New("list is empty")
	}*/

	if fl.head.key == key {
		fl.head = fl.head.next
		fl.size--
	}

	prevNode := fl.head
	current := fl.head.next

	for current != nil && current.key != key {
		prevNode = current
		current = current.next
	}

	/*if current == nil {
		return errors.New("key not found")
	}*/

	prevNode.next = current.next
	fl.size--
}

func Print_FL[T comparable](fl *ForwardList[T]) {
	ptr := fl.head
	for ptr != nil {
		fmt.Printf("%v ", ptr.key)
		ptr = ptr.next
	}
	fmt.Println()
}

func Size[T comparable](fl *ForwardList[T]) int {
	return fl.size
}

func main() {
	var fl ForwardList[int]
	AddBack(&fl, 5)
	AddBack(&fl, 6)
	Print_FL(&fl)
}
