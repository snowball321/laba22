package main

type Node[T any] struct {
	val  T
	next *Node[T]
}
