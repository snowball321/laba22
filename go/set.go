package main

import (
	"fmt"
	"os"
	"strings"
)

func hashKey(s string, seed uint64) uint64 {
	h := uint64(14695981039346656037) ^ seed
	for i := 0; i < len(s); i++ {
		h = (h ^ uint64(s[i])) * 1099511628211
	}
	h ^= h >> 33
	h *= 0xff51afd7ed558ccd
	return h ^ (h >> 33)
}

type Set struct {
	buckets           []*Node[string]
	count, collisions int
}

func (s *Set) index(k string) int { return int(hashKey(k, 0) % uint64(len(s.buckets))) }
func (s *Set) contains(k string) bool {
	if len(s.buckets) == 0 {
		return false
	}
	for p := s.buckets[s.index(k)]; p != nil; p = p.next {
		if p.val == k {
			return true
		}
	}
	return false
}
func (s *Set) insert(k string) {
	i := s.index(k)
	if s.buckets[i] != nil {
		s.collisions++
	}
	s.buckets[i] = &Node[string]{k, s.buckets[i]}
	s.count++
}
func (s *Set) add(k string) bool {
	if s.contains(k) {
		return false
	}
	if len(s.buckets) == 0 {
		s.buckets = make([]*Node[string], 10)
	}
	s.insert(k)
	if s.count*10 >= 9*len(s.buckets) {
		old := *s
		s.buckets = make([]*Node[string], 2*len(old.buckets))
		s.count = 0
		old.each(s.insert)
	}
	return true
}
func (s *Set) each(f func(string)) {
	for _, head := range s.buckets {
		for p := head; p != nil; p = p.next {
			f(p.val)
		}
	}
}
func (s *Set) remove(k string) bool {
	if len(s.buckets) == 0 {
		return false
	}
	link := &s.buckets[s.index(k)]
	for *link != nil {
		p := *link
		if p.val == k {
			*link = p.next
			s.count--
			return true
		}
		link = &p.next
	}
	return false
}

func fileSet(path, query string) {
	args := strings.Fields(query)
	check(len(args) == 2)
	op, k := args[0], args[1]
	var s Set
	data, e := os.ReadFile(path)
	check(e == nil || os.IsNotExist(e))
	for _, x := range strings.Fields(string(data)) {
		s.add(x)
	}
	switch op {
	case "SET_AT":
		if s.contains(k) {
			fmt.Println("YES")
		} else {
			fmt.Println("NO")
		}
		return
	case "SETADD":
		s.add(k)
	case "SETDEL":
		s.remove(k)
	default:
		check(false)
	}
	var out strings.Builder
	s.each(func(x string) { out.WriteString(x + "\n") })
	check(os.WriteFile(path, []byte(out.String()), 0644) == nil)
}
