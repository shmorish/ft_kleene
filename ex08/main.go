package main

import (
	"fmt"
	"os"

	"ft_kleene/automaton"
)

func main() {
	regexes := []string{"ab+a", "a*a*a*", "aa*a*"}
	if len(os.Args) == 2 {
		regexes = os.Args[1:]
	} else if len(os.Args) != 1 {
		fmt.Fprintln(os.Stderr, "usage: ex08 [regex]")
		os.Exit(1)
	}
	for _, regex := range regexes {
		nfa, err := automaton.BuildNFA(regex)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		dfa := automaton.NFAToDFA(nfa)
		fmt.Printf("nfa_to_dfa(build_nfa(%q))\n%v\n", regex, dfa)
		fmt.Printf("minimize_dfa(nfa_to_dfa(build_nfa(%q)))\n%v\n", regex, automaton.MinimizeDFA(dfa))
	}
}
