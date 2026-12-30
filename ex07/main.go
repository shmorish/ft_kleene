package main

import (
	"fmt"
	"os"

	"ft_kleene/automaton"
)

func main() {
	regexes := []string{"ab+a", "a*a", "a*b", "a*b*c", ""}
	if len(os.Args) == 2 {
		regexes = os.Args[1:]
	} else if len(os.Args) != 1 {
		fmt.Fprintln(os.Stderr, "usage: ex07 [regex]")
		os.Exit(1)
	}
	for _, regex := range regexes {
		nfa, err := automaton.BuildNFA(regex)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		// 変換前の NFA も並べ、ε遷移と行き先の重複が消えることを見比べられるようにする
		fmt.Printf("build_nfa(%q)\n%v\n", regex, nfa)
		fmt.Printf("nfa_to_dfa(build_nfa(%q))\n%v\n", regex, automaton.NFAToDFA(nfa))
	}
}
