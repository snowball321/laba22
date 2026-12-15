package main

import (
	"fmt"
)

// Для каждого ключа доступны два блока по четыре ячейки.
type Cuckoo struct {
	cells            []*string
	count, evictions int
}

func (c *Cuckoo) block(k string, side int) int {
	return (2*int(hashKey(k, uint64(side))%uint64(len(c.cells)/8)) + side) * 4
}
func (c *Cuckoo) find(k string) int {
	if len(c.cells) == 0 {
		return -1
	}
	for side := 0; side < 2; side++ {
		start := c.block(k, side)
		for j := start; j < start+4; j++ {
			if c.cells[j] != nil && *c.cells[j] == k {
				return j
			}
		}
	}
	return -1
}
func (c *Cuckoo) contains(k string) bool { return c.find(k) >= 0 }
func (c *Cuckoo) remove(k string) bool {
	i := c.find(k)
	if i < 0 {
		return false
	}
	c.cells[i] = nil
	c.count--
	return true
}
func (c *Cuckoo) grow() {
	old := c.cells
	c.cells = make([]*string, len(old)*2)
	c.count = 0
	for _, x := range old {
		if x != nil {
			c.place(*x)
		}
	}
}
func (c *Cuckoo) place(k string) {
	for step := 0; step < 128; step++ {
		start := c.block(k, step%2)
		for j := start; j < start+4; j++ {
			if c.cells[j] == nil {
				c.cells[j] = &k
				c.count++
				return
			}
		}
		i := start + (step/2)%4
		*c.cells[i], k = k, *c.cells[i]
		c.evictions++
	}
	// После цикла повторно вставляем и вытесненный ключ.
	c.grow()
	c.place(k)
}
func (c *Cuckoo) add(k string) bool {
	if c.contains(k) {
		return false
	}
	if len(c.cells) == 0 {
		c.cells = make([]*string, 40)
	}
	c.place(k)
	if c.count*10 >= 9*len(c.cells) {
		c.grow()
	}
	return true
}

func hashes(n int) {
	s := Set{buckets: make([]*Node[string], 10)}
	c := Cuckoo{cells: make([]*string, 40)}
	keys := make([]string, n)
	for i := range keys {
		k := word()
		keys[i] = k
		check(s.add(k) == c.add(k))
	}
	for _, k := range keys {
		check(s.contains(k) && c.contains(k))
	}
	fmt.Println("chains", s.count, len(s.buckets), s.collisions)
	fmt.Println("cuckoo", c.count, len(c.cells), c.evictions)
	for _, k := range keys {
		check(s.remove(k) == c.remove(k))
	}
	check(s.count == 0 && c.count == 0)
}
