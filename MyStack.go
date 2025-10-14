package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type StNode[T comparable] struct {
	key  T
	next *StNode[T]
}

type MyStack[T comparable] struct {
	head *StNode[T]
	size int
}

func NewMyStack[T comparable]() *MyStack[T] {
	return &MyStack[T]{head: nil, size: 0}
}

func (st *MyStack[T]) destroyStack() {
	current := st.head
	for current != nil {
		next := current.next
		current = nil
		current = next
	}
	st.size = 0
}

func SPUSH[T comparable](st *MyStack[T], key T) {
	newNode := &StNode[T]{key: key, next: st.head}
	st.head = newNode
	st.size++
}

func SPOP[T comparable](st *MyStack[T]) {
	if st.head == nil {
		return
	}
	st.head = st.head.next
	st.size--
}

func PRINT_STACK[T comparable](st *MyStack[T]) {
	ptr := st.head
	for ptr != nil {
		fmt.Print(ptr.key, " ")
		ptr = ptr.next
	}
	fmt.Println()
}

func SGET_head[T comparable](st *MyStack[T]) T {
	if st.head == nil {
		var zero T
		return zero
	}
	return st.head.key
}

func stackWriteFile[T comparable](st *MyStack[T], filename string) {
	file, err := os.Create(filename)
	if err != nil {
		return
	}
	defer file.Close()

	file.WriteString(strconv.Itoa(st.size) + " ")
	current := st.head
	for current != nil {
		file.WriteString(fmt.Sprint(current.key) + " ")
		current = current.next
	}
}

func stackReadFile[T comparable](st *MyStack[T], filename string) {
	st.destroyStack()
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
	temp := make([]T, 0)
	for i := 1; i <= listsize && i < len(fields); i++ {
		var data T
		fmt.Sscan(fields[i], &data)
		temp = append(temp, data)
	}
	for i := len(temp) - 1; i >= 0; i-- {
		SPUSH(st, temp[i])
	}
}
