package main

import (
	"fmt"
)

type TreeNode struct {
	val         string
	left, right *TreeNode
}
type Queue struct {
	head, tail *Node[*TreeNode]
	size       int
}

func (q *Queue) push(t *TreeNode) {
	if t == nil {
		return
	}
	p := &Node[*TreeNode]{val: t}
	if q.tail == nil {
		q.head = p
	} else {
		q.tail.next = p
	}
	q.tail = p
	q.size++
}
func (q *Queue) pop() *TreeNode {
	v := q.head.val
	q.head = q.head.next
	if q.head == nil {
		q.tail = nil
	}
	q.size--
	return v
}
func tree(n int) {
	nodes := make([]TreeNode, n)
	var q Queue
	for i := range nodes {
		nodes[i].val = word()
		if i == 0 {
			q.push(&nodes[i])
		} else if i%2 == 1 {
			nodes[(i-1)/2].left = &nodes[i]
		} else {
			nodes[(i-1)/2].right = &nodes[i]
		}
	}
	for reverse := false; q.size > 0; reverse = !reverse {
		level := make([]string, q.size)
		for i := range level {
			p := q.pop()
			j := i
			if reverse {
				j = len(level) - 1 - i
			}
			level[j] = p.val
			q.push(p.left)
			q.push(p.right)
		}
		for _, x := range level {
			fmt.Print(x, " ")
		}
	}
	fmt.Println()
}
