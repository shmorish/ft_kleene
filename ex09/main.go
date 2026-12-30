package main

import (
	"fmt"
	"os"

	"ft_kleene/automaton"
)

func main() {
	cases := [][]string{{"ab+", "a"}, {"ab+", "abb"}, {"a*b+c", "bbc"}, {"a*b+c", "aac"}, {"hello +world", "hello   world"}, {"a*", ""}}
	if len(os.Args) == 3 {
		cases = [][]string{os.Args[1:]}
	} else if len(os.Args) != 1 {
		fmt.Fprintln(os.Stderr, "usage: ex09 [regex s]")
		os.Exit(1)
	}
	for _, c := range cases {
		ok, err := automaton.IsStrValidForRegex(c[0], c[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		fmt.Printf("is_str_valid_for_regex(%q, %q) -> %v\n", c[0], c[1], ok)
	}
}
