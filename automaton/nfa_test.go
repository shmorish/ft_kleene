package automaton

import (
	"strings"
	"testing"
)

func TestBuildNFA(t *testing.T) {
	for _, c := range []struct{ regex, want string }{
		{"ab+a", `alphabet: "ab"
states: q0, q1, q2, qF
initial: q0
finals: qF
q0 --a--> q1
q1 --b--> q2
q2 --b--> q2
q2 --a--> qF
`},
		{"a*a", `alphabet: "a"
states: q0, q1, qF
initial: q0
finals: qF
q0 --ε--> q1
q1 --a--> q1
q1 --a--> qF
`},
		{"a \n+", `alphabet: "a \n"
states: q0, q1, q2, qF
initial: q0
finals: qF
q0 --a--> q1
q1 --' '--> q2
q2 --'\n'--> qF
qF --'\n'--> qF
`},
		{"", `alphabet: ""
states: q0
initial: q0
finals: q0
`},
	} {
		nfa, err := BuildNFA(c.regex)
		if err != nil {
			t.Errorf("BuildNFA(%q): %v", c.regex, err)
		} else if got := nfa.String(); got != c.want {
			t.Errorf("BuildNFA(%q) =\n%swant\n%s", c.regex, got, c.want)
		}
	}
}

func TestBuildNFARepeatedOperators(t *testing.T) {
	for regex, same := range map[string]string{"a**": "a*", "a+*": "a*", "a*+": "a*", "a++": "a+"} {
		got, err := BuildNFA(regex)
		if err != nil {
			t.Errorf("BuildNFA(%q): %v", regex, err)
			continue
		}
		want, _ := BuildNFA(same)
		if got.String() != want.String() {
			t.Errorf("BuildNFA(%q) =\n%swant\n%s", regex, got, want)
		}
	}
}

func TestBuildNFAAcceptsWholeAlphabet(t *testing.T) {
	for c := rune(0); c < 256; c++ {
		valid := c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == ' ' || c >= '\t' && c <= '\r'
		if _, err := BuildNFA(string(c)); (err == nil) != valid {
			t.Errorf("BuildNFA(%q): err = %v, want valid = %v", string(c), err, valid)
		}
	}
}

func TestBuildNFAErrors(t *testing.T) {
	for _, regex := range []string{"*", "+", "*a", "+a", "a.b", "a|b", "(a)", "é", "aあ", "a\x00", "\xff"} {
		if _, err := BuildNFA(regex); err == nil {
			t.Errorf("BuildNFA(%q): want error", regex)
		}
	}
}

func TestBuildNFAIsLinear(t *testing.T) {
	const terms = 10000
	nfa, err := BuildNFA(strings.Repeat("a*", terms))
	if err != nil {
		t.Fatal(err)
	}
	edges := 0
	for _, next := range nfa.Next {
		for _, to := range next {
			edges += len(to)
		}
	}
	if len(nfa.Next) != terms+1 || edges != 2*terms {
		t.Errorf("%d states, %d edges, want %d, %d", len(nfa.Next), edges, terms+1, 2*terms)
	}
}
