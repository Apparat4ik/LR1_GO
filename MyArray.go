package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type ArNode[T comparable] struct {
	key T
}

type MyArray[T comparable] struct {
	data     []ArNode[T]
	size     int
	capacity int
}

func NewMyArray[T comparable](initCap int) *MyArray[T] {
	return &MyArray[T]{
		data:     make([]ArNode[T], initCap),
		capacity: initCap,
		size:     0,
	}
}

func MPUSH_back[T comparable](ar *MyArray[T], key T) {
	if ar.size >= ar.capacity {
		return
	}
	ar.data[ar.size].key = key
	ar.size++
}

func MPUSH_index[T comparable](ar *MyArray[T], index int, key T) {
	if index >= ar.size || index < 0 {
		panic("Array index out of bounds")
	}

	for i := ar.size - 1; i >= index; i-- {
		ar.data[i+1] = ar.data[i]
	}
	ar.data[index].key = key
	ar.size++
}

func MGET[T comparable](ar *MyArray[T], index int) T {
	if index >= ar.size || index < 0 {
		panic("Array index out of bounds")
	}
	return ar.data[index].key
}

func MDEL[T comparable](ar *MyArray[T], index int) {
	if index >= ar.size || index < 0 {
		panic("Array index out of bounds")
	}
	for i := index; i < ar.size-1; i++ {
		ar.data[i] = ar.data[i+1]
	}
	var zero T
	ar.data[ar.size-1].key = zero
	ar.size--
}

func MSWAP[T comparable](ar *MyArray[T], index int, swapkey T) {
	if index >= ar.size || index < 0 {
		panic("Array index out of bounds")
	}
	ar.data[index].key = swapkey
}

func PRINT_ARRAY[T comparable](ar *MyArray[T]) {
	for i := 0; i < ar.size; i++ {
		fmt.Print(ar.data[i].key, " ")
	}
	fmt.Println()
}

func MSIZE[T comparable](ar *MyArray[T]) int {
	return ar.size
}

func arrayWriteFile[T comparable](ar *MyArray[T], filename string) {
	file, err := os.Create(filename)
	if err != nil {
		return
	}
	defer file.Close()

	file.WriteString(strconv.Itoa(ar.size) + " ")
	for i := 0; i < ar.size; i++ {
		file.WriteString(fmt.Sprint(ar.data[i].key) + " ")
	}
}

func arrayReadFile[T comparable](ar *MyArray[T], filename string) {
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
	
	ar.size = 0
	ar.data = make([]ArNode[T], ar.capacity)

	for i := 1; i <= listsize && i < len(fields); i++ {
		var value T
		fmt.Sscan(fields[i], &value)
		MPUSH_back(ar, value)
	}
}
