package main

import (
	"fmt"
	"sort"
	"strconv"
	"time"
)

type Entry struct{ key, value string }
type Chains struct {
	buckets           []*Node[Entry]
	count, collisions int
}

func newChains() *Chains { return &Chains{buckets: make([]*Node[Entry], 10)} }
func (s *Chains) link(k string) **Node[Entry] {
	p := &s.buckets[hashKey(k, 0)%uint64(len(s.buckets))]
	for *p != nil && (*p).val.key != k {
		p = &(*p).next
	}
	return p
}
func (s *Chains) get(k string) (string, bool) {
	if p := *s.link(k); p != nil {
		return p.val.value, true
	}
	return "", false
}
func (s *Chains) insert(e Entry) {
	i := hashKey(e.key, 0) % uint64(len(s.buckets))
	if s.buckets[i] != nil {
		s.collisions++
	}
	s.buckets[i] = &Node[Entry]{e, s.buckets[i]}
}
func (s *Chains) put(k, v string) bool {
	if p := *s.link(k); p != nil {
		p.val.value = v
		return false
	}
	s.insert(Entry{k, v})
	s.count++
	if s.count*10 >= 9*len(s.buckets) {
		old := s.buckets
		s.buckets = make([]*Node[Entry], 2*len(old))
		for _, head := range old {
			for p := head; p != nil; p = p.next {
				s.insert(p.val)
			}
		}
	}
	return true
}
func (s *Chains) remove(k string) bool {
	p := s.link(k)
	if *p == nil {
		return false
	}
	*p = (*p).next
	s.count--
	return true
}

// В каждой половине массива у ключа есть одна допустимая позиция.
type Cuckoo struct {
	cells            []*Entry
	seed             uint64
	count, evictions int
}

func newCuckoo() *Cuckoo { return &Cuckoo{cells: make([]*Entry, 10)} }
func (c *Cuckoo) index(k string, side int) int {
	half := len(c.cells) / 2
	return side*half + int(hashKey(k, c.seed+uint64(side))%uint64(half))
}
func (c *Cuckoo) findKey(k string) int {
	for side := 0; side < 2; side++ {
		i := c.index(k, side)
		if e := c.cells[i]; e != nil && e.key == k {
			return i
		}
	}
	return -1
}
func (c *Cuckoo) get(k string) (string, bool) {
	if i := c.findKey(k); i >= 0 {
		return c.cells[i].value, true
	}
	return "", false
}

// При цикле возвращаем пару, которая осталась вне таблицы.
func (c *Cuckoo) place(e *Entry) *Entry {
	for step := 0; step < 128; step++ {
		i := c.index(e.key, step%2)
		c.cells[i], e = e, c.cells[i]
		if e == nil {
			return nil
		}
		c.evictions++
	}
	return e
}
func (c *Cuckoo) rebuild(size int, pending *Entry) {
	items := []*Entry{pending}
	for _, e := range c.cells {
		if e != nil {
			items = append(items, e)
		}
	}
	for attempt := 0; ; attempt++ {
		if attempt > 0 && attempt%4 == 0 {
			size *= 2
		}
		c.seed += 2
		c.cells = make([]*Entry, size)
		ok := true
		for _, e := range items {
			if c.place(e) != nil {
				ok = false
				break
			}
		}
		if ok {
			return
		}
	}
}
func (c *Cuckoo) put(k, v string) bool {
	if i := c.findKey(k); i >= 0 {
		c.cells[i].value = v
		return false
	}
	e := &Entry{k, v}
	c.count++
	if c.count*10 >= 9*len(c.cells) {
		c.rebuild(2*len(c.cells), e)
	} else if pending := c.place(e); pending != nil {
		c.rebuild(len(c.cells), pending)
	}
	return true
}
func (c *Cuckoo) remove(k string) bool {
	i := c.findKey(k)
	if i < 0 {
		return false
	}
	c.cells[i] = nil
	c.count--
	return true
}
func hashes(n int) {
	s, c := newChains(), newCuckoo()
	for i := 0; i < n; i++ {
		op, k := word(), word()
		switch op {
		case "SET":
			v := word()
			check(s.put(k, v) == c.put(k, v))
		case "GET":
			v, ok := s.get(k)
			w, found := c.get(k)
			check(ok == found && v == w)
			if ok {
				fmt.Println(v)
			} else {
				fmt.Println("NOT_FOUND")
			}
		case "DEL":
			ok := s.remove(k)
			check(ok == c.remove(k))
			if ok {
				fmt.Println("OK")
			} else {
				fmt.Println("NOT_FOUND")
			}
		default:
			check(false)
		}
	}
	fmt.Println("chains", s.count, len(s.buckets), s.collisions)
	fmt.Println("cuckoo", c.count, len(c.cells), c.evictions)
}

type benchmarkTable interface {
	put(string, string) bool
	get(string) (string, bool)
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
			if table.put(k, "value") {
				added++
			}
		}
		middle := time.Now()
		for _, k := range keys {
			if v, ok := table.get(k); ok && v == "value" {
				found++
			}
		}
		end := time.Now()
		check(added == len(keys) && found == len(keys))
		insertion[run] = float64(middle.Sub(start).Nanoseconds()) / 1000
		search[run] = float64(end.Sub(middle).Nanoseconds()) / 1000
		switch t := table.(type) {
		case *Chains:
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
		measure(keys, func() benchmarkTable { return newChains() }).print()
		measure(keys, func() benchmarkTable { return newCuckoo() }).print()
		fmt.Println()
	}
}
