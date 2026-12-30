package automaton

import (
	"fmt"
	"math/rand"
	"reflect"
	"testing"
)

type edges = map[rune]int

func finals(states ...int) map[int]bool {
	set := map[int]bool{}
	for _, s := range states {
		set[s] = true
	}
	return set
}

func TestMinimizeDFA(t *testing.T) {
	ab := []rune("ab")
	empty := DFA{ab, []map[rune]int{{}}, finals()}
	subject := DFA{ab, []map[rune]int{{'a': 1}, {'b': 2}, {'a': 3, 'b': 2}, {}}, finals(3)}
	for _, c := range []struct {
		name     string
		in, want DFA
	}{
		{"課題の例 ab+a", subject, subject},
		{"等価な状態 a*a*a*", DFA{ab, []map[rune]int{{'a': 1}, {'a': 2}, {'a': 2}}, finals(0, 1, 2)},
			DFA{ab, []map[rune]int{{'a': 0}}, finals(0)}},
		{"到達不能状態", DFA{ab, []map[rune]int{{'b': 2}, {'a': 2}, {}}, finals(1, 2)},
			DFA{ab, []map[rune]int{{'b': 1}, {}}, finals(1)}},
		{"死状態", DFA{ab, []map[rune]int{{'a': 1, 'b': 2}, {}, {'a': 2, 'b': 3}, {'b': 2}}, finals(1)},
			DFA{ab, []map[rune]int{{'a': 1}, {}}, finals(1)}},
		{"空言語", DFA{ab, []map[rune]int{{'a': 1}, {'b': 0}}, finals()}, empty},
		{"受理状態に到達できない", DFA{ab, []map[rune]int{{'a': 0}, {}}, finals(1)}, empty},
		{"全状態が受理", DFA{ab, []map[rune]int{{'a': 1, 'b': 0}, {'a': 0, 'b': 1}}, finals(0, 1)},
			DFA{ab, []map[rune]int{{'a': 0, 'b': 0}}, finals(0)}},
		{"空のアルファベット", DFA{nil, []map[rune]int{{}}, finals(0)}, DFA{nil, []map[rune]int{{}}, finals(0)}},
	} {
		if got := MinimizeDFA(c.in); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s:\ngot\n%vwant\n%v", c.name, got, c.want)
		}
	}
}

func randomDFA(r *rand.Rand) DFA {
	n := 1 + r.Intn(8)
	dfa := DFA{Alphabet: []rune("abc")[:2+r.Intn(2)], Finals: map[int]bool{}}
	for s := 0; s < n; s++ {
		row := edges{}
		for _, c := range dfa.Alphabet {
			if r.Intn(5) > 0 {
				row[c] = r.Intn(n)
			}
		}
		dfa.Next = append(dfa.Next, row)
		if r.Intn(3) == 0 {
			dfa.Finals[s] = true
		}
	}
	return dfa
}

// step は1文字進める。遷移が無ければ -1（以後ずっと拒否）。
func step(dfa DFA, s int, c rune) int {
	if s >= 0 {
		if to, ok := dfa.Next[s][c]; ok {
			return to
		}
	}
	return -1
}

// sameLanguage は、状態 s と t から長さ depth 以下の全文字列を読んだ結果が一致するかを返す。
func sameLanguage(a, b DFA, s, t, depth int) bool {
	if a.Finals[s] != b.Finals[t] {
		return false
	}
	if depth == 0 {
		return true
	}
	for _, c := range a.Alphabet {
		if !sameLanguage(a, b, step(a, s, c), step(b, t, c), depth-1) {
			return false
		}
	}
	return true
}

// naiveMinimalCount は、状態の組を総当たりで区別して最小の状態数を数える。
func naiveMinimalCount(dfa DFA) int {
	type pair struct{ s, t int }
	different := map[pair]bool{}
	for changed := true; changed; {
		changed = false
		for s := -1; s < len(dfa.Next); s++ {
			for t := -1; t < len(dfa.Next); t++ {
				diff := dfa.Finals[s] != dfa.Finals[t]
				for _, c := range dfa.Alphabet {
					diff = diff || different[pair{step(dfa, s, c), step(dfa, t, c)}]
				}
				if diff && !different[pair{s, t}] {
					different[pair{s, t}] = true
					changed = true
				}
			}
		}
	}

	reachable := []int{0}
	seen := map[int]bool{0: true, -1: true}
	for i := 0; i < len(reachable); i++ {
		for _, c := range dfa.Alphabet {
			if to := step(dfa, reachable[i], c); !seen[to] {
				seen[to] = true
				reachable = append(reachable, to)
			}
		}
	}

	// 死状態 -1 とも、既に数えた状態とも区別できるものだけを数える。
	kept := []int{-1}
	for _, s := range reachable {
		isNew := true
		for _, k := range kept {
			isNew = isNew && different[pair{s, k}]
		}
		if isNew {
			kept = append(kept, s)
		}
	}
	if len(kept) == 1 {
		return 1 // 空言語でも初期状態は必要
	}
	return len(kept) - 1
}

func TestMinimizeRandomDFA(t *testing.T) {
	r := rand.New(rand.NewSource(42))
	for i := 0; i < 500; i++ {
		dfa := randomDFA(r)
		before := fmt.Sprintf("%#v", dfa)
		got := MinimizeDFA(dfa)
		if fmt.Sprintf("%#v", dfa) != before {
			t.Fatalf("入力が変更された:\n%s", before)
		}
		if !sameLanguage(dfa, got, 0, 0, 7) {
			t.Fatalf("言語が変わった:\n%v->\n%v", dfa, got)
		}
		if want := naiveMinimalCount(dfa); len(got.Next) != want {
			t.Fatalf("状態数 %d, want %d:\n%v->\n%v", len(got.Next), want, dfa, got)
		}
		if !reflect.DeepEqual(got, MinimizeDFA(dfa)) {
			t.Fatalf("実行ごとに結果が違う:\n%v", dfa)
		}
	}
}

// 一本道は1回の分割で1状態ずつしか区別できず、O(n²) の実装では終わらない。
func TestMinimizeLongChain(t *testing.T) {
	const n = 200000
	dfa := DFA{Alphabet: []rune("ab"), Next: make([]map[rune]int, n), Finals: finals(n - 1)}
	for s := 0; s < n-1; s++ {
		dfa.Next[s] = edges{'a': s + 1}
	}
	if got := len(MinimizeDFA(dfa).Next); got != n {
		t.Errorf("状態数 %d, want %d", got, n)
	}
}
