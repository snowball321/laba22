package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

var in = bufio.NewReader(os.Stdin)

func check(ok bool) {
	if !ok {
		fmt.Fprintln(os.Stderr, "Ошибка ввода или файла")
		os.Exit(1)
	}
}
func word() string { var x string; _, err := fmt.Fscan(in, &x); check(err == nil); return x }
func number() int  { x, e := strconv.ParseInt(word(), 10, 32); check(e == nil); return int(x) }
func length() int  { n := number(); check(n >= 0); return n }

func main() {
	args := os.Args[1:]
	if len(args) == 4 && args[0] == "--file" && args[2] == "--query" {
		fileSet(args[1], args[3])
		return
	}
	check(len(args) == 1)
	switch args[0] {
	case "1":
		brackets()
	case "3":
		partition(length())
	case "4":
		subarrays(length())
	case "5":
		tree(length())
	case "6":
		hashes(length())
	case "6.1":
		benchmarkHashes()
	case "7":
		cache()
	default:
		check(false)
	}
}
