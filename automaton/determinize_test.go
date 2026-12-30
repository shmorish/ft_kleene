package automaton

import (
	"reflect"
	"testing"
)

// 入力は手書きの NFA にして、BuildNFA の実装に依存しないようにする。
var determinizeCases = []struct {
	name   string
	nfa    NFA
	states int // DFA の状態数
}{
	{"ab+a", NFA{
		Alphabet: []rune("ab"),
		Next:     []map[rune][]int{{'a': {1}}, {'b': {2}}, {Epsilon: {1}, 'a': {3}}, {}},
		Finals:   map[int]bool{3: true},
	}, 4},
	{"ε遷移の連鎖だけで受理", NFA{
		Alphabet: []rune("a"),
		Next:     []map[rune][]int{{Epsilon: {1}}, {Epsilon: {2}}, {'a': {2}}},
		Finals:   map[int]bool{2: true},
	}, 2},
	{"ε閉路", NFA{
		Alphabet: []rune("ab"),
		Next:     []map[rune][]int{{Epsilon: {0, 1}}, {Epsilon: {2}, 'a': {1}}, {Epsilon: {0}, 'b': {3}}, {}},
		Finals:   map[int]bool{3: true},
	}, 2},
	{"非決定的な a*a", NFA{
		Alphabet: []rune("a"),
		Next:     []map[rune][]int{{'a': {0, 1}}, {}},
		Finals:   map[int]bool{1: true},
	}, 2},
	// 直近3文字それぞれが a だったかを覚える必要があるので、最小でも 2^3 状態になる
	{"後ろから3文字目が a", NFA{
		Alphabet: []rune("ab"),
		Next:     []map[rune][]int{{'a': {0, 1}, 'b': {0}}, {'a': {2}, 'b': {2}}, {'a': {3}, 'b': {3}}, {}},
		Finals:   map[int]bool{3: true},
	}, 8},
	{"受理状態なし", NFA{
		Alphabet: []rune("a"),
		Next:     []map[rune][]int{{'a': {0}}},
		Finals:   map[int]bool{},
	}, 1},
	{"文字なし", NFA{Next: []map[rune][]int{{}}, Finals: map[int]bool{0: true}}, 1},
}

func TestNFAToDFAExample(t *testing.T) {
	want := `alphabet: "ab"
states: q0, q1, q2, qF
initial: q0
finals: qF
q0 --a--> q1
q1 --b--> q2
q2 --b--> q2
q2 --a--> qF
`
	if got := NFAToDFA(determinizeCases[0].nfa).String(); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

// 長さ7以下の全文字列で、変換の前後の受理結果が同じことを確かめる。
func TestNFAToDFAEquivalent(t *testing.T) {
	for _, c := range determinizeCases {
		t.Run(c.name, func(t *testing.T) {
			before := c.nfa.String()
			dfa := NFAToDFA(c.nfa)
			if c.nfa.String() != before {
				t.Error("入力の NFA が変更された")
			}
			if len(dfa.Next) != c.states {
				t.Errorf("状態数 = %d, want %d", len(dfa.Next), c.states)
			}
			words := []string{""}
			for i := 0; i < len(words); i++ {
				w := words[i]
				if got, want := dfa.Accepts(w), simulateNFA(c.nfa, w); got != want {
					t.Errorf("%q: DFA = %v, NFA = %v", w, got, want)
				}
				if len(w) < 7 {
					for _, r := range c.nfa.Alphabet {
						words = append(words, w+string(r))
					}
				}
			}
		})
	}
}

// simulateNFA は居られる状態の集合を1文字ずつ進める。
// closure の誤りを見逃さないよう、ε遷移は「変化しなくなるまで足す」別の方法で計算する。
func simulateNFA(n NFA, w string) bool {
	expand := func(set map[int]bool) map[int]bool {
		for {
			next := map[int]bool{}
			for s := range set {
				next[s] = true
				for _, to := range n.Next[s][Epsilon] {
					next[to] = true
				}
			}
			if reflect.DeepEqual(next, set) {
				return set
			}
			set = next
		}
	}
	current := expand(map[int]bool{0: true})
	for _, c := range w {
		next := map[int]bool{}
		for s := range current {
			for _, to := range n.Next[s][c] {
				next[to] = true
			}
		}
		current = expand(next)
	}
	for s := range current {
		if n.Finals[s] {
			return true
		}
	}
	return false
}
