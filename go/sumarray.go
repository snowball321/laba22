package main

import (
	"fmt"
)

type MyArray struct {
	data []int
	size int
}

func (a *MyArray) pushBack(x int) {
	if a.size == len(a.data) {
		capacity := 2 * a.size
		if capacity == 0 {
			capacity = 4
		}
		buf := make([]int, capacity)
		copy(buf, a.data)
		a.data = buf
	}
	a.data[a.size] = x
	a.size++
}
func subarrays(n int) {
	target := number()
	var a MyArray
	starts := map[int][]int{0: {0}}
	sum := 0
	found := false
	for i := 0; i < n; i++ {
		x := number()
		a.pushBack(x)
		sum += x
		for _, left := range starts[sum-target] {
			found = true
			for j := left; j <= i; j++ {
				fmt.Print(a.data[j], " ")
			}
			fmt.Println()
		}
		starts[sum] = append(starts[sum], i+1)
	}
	if !found {
		fmt.Println("NONE")
	}
}
