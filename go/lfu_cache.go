package main

import "fmt"

type DoublyNode struct {
	key, value, freq int
	prev, next       *DoublyNode
}
type LFU struct {
	capacity   int
	index      map[int]*DoublyNode
	head, tail *DoublyNode
}

func newLFU(capacity int) *LFU { return &LFU{capacity: capacity, index: make(map[int]*DoublyNode)} }
func (c *LFU) unlink(p *DoublyNode) {
	if p.prev != nil {
		p.prev.next = p.next
	} else {
		c.head = p.next
	}
	if p.next != nil {
		p.next.prev = p.prev
	} else {
		c.tail = p.prev
	}
}
func (c *LFU) pushBack(p *DoublyNode) {
	p.prev = c.tail
	p.next = nil
	if c.tail != nil {
		c.tail.next = p
	} else {
		c.head = p
	}
	c.tail = p
}
func (c *LFU) get(k int) int {
	p := c.index[k]
	if p == nil {
		return -1
	}
	p.freq++
	c.unlink(p)
	c.pushBack(p)
	return p.value
}
func (c *LFU) set(k, v int) {
	if c.capacity == 0 {
		return
	}
	if p := c.index[k]; p != nil {
		c.get(k)
		p.value = v
		return
	}
	if len(c.index) == c.capacity {
		victim := c.head
		for p := victim.next; p != nil; p = p.next {
			if p.freq < victim.freq {
				victim = p
			}
		}
		c.unlink(victim)
		delete(c.index, victim.key)
	}
	p := &DoublyNode{key: k, value: v, freq: 1}
	c.index[k] = p
	c.pushBack(p)
}
func cache() {
	c := newLFU(length())
	for q := length(); q > 0; q-- {
		op := word()
		k := number()
		if op == "GET" {
			fmt.Print(c.get(k), " ")
		} else {
			check(op == "SET")
			c.set(k, number())
		}
	}
	fmt.Println()
}
