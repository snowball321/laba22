package main

import (
	"fmt"
	"strings"
)

type Stack struct{ top *Node[int] }

func (s *Stack) push(i int) { s.top = &Node[int]{i, s.top} }
func (s *Stack) pop() int   { i := s.top.val; s.top = s.top.next; return i }
func brackets() {
	line, _ := in.ReadString('\n')
	line = strings.TrimSuffix(line, "\n")
	var s Stack
	skip := make([]bool, len(line))
	for i, c := range line {
		if c == '(' {
			s.push(i)
		} else if c == ')' {
			if s.top == nil {
				skip[i] = true
			} else {
				s.pop()
			}
		}
	}
	for s.top != nil {
		skip[s.pop()] = true
	}
	var result strings.Builder
	for i := 0; i < len(line); i++ {
		if !skip[i] {
			result.WriteByte(line[i])
		}
	}
	fmt.Println(result.String())
}
