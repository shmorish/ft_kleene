package automaton

import (
	"fmt"
	"slices"
)

// NFAToDFA は部分集合構成法で NFA を等価な DFA に変換する。
// NFA が「同時に居られる状態の集合」1つを、DFA の状態1つとして扱う。
//
// n を NFA の状態数とすると、部分集合は 2^n 個あるので DFA の状態は最悪 O(2^n) 個。
// 初期状態から届く集合だけを作るので、普通はずっと少ない。
// 厳密には、集合1つの処理に n と文字数の多項式の時間がかかり、記録にも O(n + 文字数) の
// 空間を使うので、全体は O(2^n × 多項式) になる。指数の部分が支配的。
func NFAToDFA(nfa NFA) DFA {
	dfa := DFA{Alphabet: slices.Clone(nfa.Alphabet), Finals: map[int]bool{}}
	var sets [][]int        // sets[DFAの状態] = 対応する NFA の状態集合
	ids := map[string]int{} // 集合 → DFA の状態番号

	// stateFor は集合に対応する DFA の状態番号を返す。初めて見る集合なら状態を増やす。
	stateFor := func(set []int) int {
		key := fmt.Sprint(set) // スライスは map のキーにできない。集合はソート済みなので表記は1通り
		id, seen := ids[key]
		if !seen {
			id = len(sets)
			ids[key] = id
			sets = append(sets, set)
			dfa.Next = append(dfa.Next, map[rune]int{})
			// 1つでも受理状態に居られるなら、NFA は受理できる
			if slices.ContainsFunc(set, func(s int) bool { return nfa.Finals[s] }) {
				dfa.Finals[id] = true
			}
		}
		return id
	}

	stateFor(closure(nfa, []int{0}))
	// sets は処理中に伸びる。先頭から順に処理するので、そのまま幅優先の待ち行列になる
	for from := 0; from < len(sets); from++ {
		for _, c := range dfa.Alphabet {
			var moved []int
			for _, s := range sets[from] {
				moved = append(moved, nfa.Next[s][c]...)
			}
			if len(moved) > 0 { // 空集合は作らない。遷移が無いことが拒否を表す
				dfa.Next[from][c] = stateFor(closure(nfa, moved))
			}
		}
	}
	return dfa
}

// closure は states からε遷移だけで届く状態の集合（ε閉包）を、番号順の列で返す。
// 各状態を1回しか広げないので、ε閉路があっても止まる。
// 時間は O(n + len(states) + ε遷移の数)、空間も同じ。
func closure(nfa NFA, states []int) []int {
	reached := make([]bool, len(nfa.Next))
	todo := slices.Clone(states) // 呼び出し元の列を書き換えない
	for len(todo) > 0 {
		s := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		if !reached[s] {
			reached[s] = true
			todo = append(todo, nfa.Next[s][Epsilon]...)
		}
	}
	var set []int
	for s, ok := range reached {
		if ok {
			set = append(set, s)
		}
	}
	return set
}
