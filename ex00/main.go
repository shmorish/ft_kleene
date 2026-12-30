package main

import (
	"fmt"
	"os"
)

// Concat は2つの文字列を連結する。時間・空間とも O(|s1| + |s2|)。
func Concat(s1, s2 string) string {
	return s1 + s2
}

func main() {
	if len(os.Args) == 3 {
		fmt.Printf("%q\n", Concat(os.Args[1], os.Args[2]))
		return
	}
	if len(os.Args) != 1 {
		fmt.Fprintln(os.Stderr, "usage: ex00 [s1 s2]")
		os.Exit(1)
	}
	for _, c := range [][2]string{{"hello ", "world!"}, {"", "abc"}, {"abc", ""}, {"", ""}} {
		fmt.Printf("concat(%q, %q) -> %q\n", c[0], c[1], Concat(c[0], c[1]))
	}
}
