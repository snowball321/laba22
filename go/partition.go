package main

import (
	"fmt"
	"strconv"
)

func partition(n int) {
	var s Set
	var a []int
	total := 0
	for i := 0; i < n; i++ {
		x := number()
		check(x > 0)
		if s.add(strconv.Itoa(x)) {
			a = append(a, x)
			total += x
		}
	}
	// Обратный обход исключает повторное использование текущего числа.
	last := map[int]int{}
	sums := []int{0}
	best := 0
	for i, x := range a {
		if best == total/2 {
			break
		}
		for j := len(sums) - 1; j >= 0; j-- {
			v := sums[j] + x
			if _, ok := last[v]; !ok && v <= total/2 {
				last[v] = i
				sums = append(sums, v)
				if v > best {
					best = v
				}
			}
		}
	}
	for v := best; v > 0; {
		x := a[last[v]]
		s.remove(strconv.Itoa(x))
		v -= x
	}
	for _, remaining := range []bool{false, true} {
		for _, x := range a {
			if s.contains(strconv.Itoa(x)) == remaining {
				fmt.Print(x, " ")
			}
		}
		fmt.Println()
	}
	fmt.Println(total - 2*best)
}
