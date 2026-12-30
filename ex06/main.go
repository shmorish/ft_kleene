package main

import (
	"fmt"
	"os"

	"ft_kleene/automaton"
)

func main() {
	// a*a は q1 から a で2か所へ進めるので非決定的になる。
	regexes := []string{"ab+a", "a*b", "a*a", "a +b", ""}
	if len(os.Args) == 2 {
		regexes = os.Args[1:]
	} else if len(os.Args) != 1 {
		fmt.Fprintln(os.Stderr, "usage: ex06 [regex]")
		os.Exit(1)
	}
	for _, regex := range regexes {
		nfa, err := automaton.BuildNFA(regex)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		fmt.Printf("build_nfa(%q)\n%v\n", regex, nfa)
	}
}
