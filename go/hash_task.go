package main

import (
	"fmt"
	"sort"
	"strconv"
	"time"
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

type benchmarkTable interface {
	add(string) bool
	contains(string) bool
}

type result struct {
	capacity, events   int
	insertUs, searchUs float64
}

// Время всей серии операций без подготовки ключей и создания таблицы.
func measure(keys []string, create func() benchmarkTable) result {
	var insertion, search [11]float64
	var r result
	for run := range insertion {
		table := create()
		added, found := 0, 0
		start := time.Now()
		for _, k := range keys {
			if table.add(k) {
				added++
			}
		}
		middle := time.Now()
		for _, k := range keys {
			if table.contains(k) {
				found++
			}
		}
		end := time.Now()
		check(added == len(keys) && found == len(keys))
		insertion[run] = float64(middle.Sub(start).Nanoseconds()) / 1000
		search[run] = float64(end.Sub(middle).Nanoseconds()) / 1000
		switch t := table.(type) {
		case *Set:
			r.capacity, r.events = len(t.buckets), t.collisions
		case *Cuckoo:
			r.capacity, r.events = len(t.cells), t.evictions
		}
	}
	sort.Float64s(insertion[:])
	sort.Float64s(search[:])
	r.insertUs, r.searchUs = insertion[len(insertion)/2], search[len(search)/2]
	return r
}

func (r result) print() {
	fmt.Printf(" | %5d %8.1f %8.1f %10d", r.capacity, r.insertUs, r.searchUs, r.events)
}

func benchmarkHashes() {
	fmt.Println("Время в мкс, медиана 11 запусков")
	fmt.Println("      |          Метод цепочек             |       Хеширование кукушки")
	fmt.Println("    N |   Cap  Вставка    Поиск   Коллизии |   Cap  Вставка    Поиск Вытеснения")
	for _, n := range []int{100, 200, 300, 450, 1000, 10000} {
		keys := make([]string, n)
		for i := range keys {
			keys[i] = strconv.Itoa(i + 1)
		}
		fmt.Printf("%5d", n)
		measure(keys, func() benchmarkTable { return &Set{buckets: make([]*Node[string], 10)} }).print()
		measure(keys, func() benchmarkTable { return &Cuckoo{cells: make([]*string, 40)} }).print()
		fmt.Println()
	}
}
