package main

import (
	"fmt"
	"os"

	"ft_kleene/automaton"
)

func main() {
	if len(os.Args) == 2 {
		nfa, err := automaton.BuildNFA(os.Args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		fmt.Print(nfa)
		return
	}
	if len(os.Args) != 1 {
		fmt.Fprintln(os.Stderr, "usage: ex06 [regex]")
		os.Exit(1)
	}
	// a*a は q1 から a で2か所へ進めるので非決定的になる。
	for _, regex := range []string{"ab+a", "a*b", "a*a", "a +b", ""} {
		nfa, err := automaton.BuildNFA(regex)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		fmt.Printf("build_nfa(%q)\n%s\n", regex, nfa)
	}
}
