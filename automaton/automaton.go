// Package automaton は ex06〜ex09 で共有する有限オートマトンを提供する。
package automaton

import (
	"fmt"
	"strings"
	"unicode"
)

// Epsilon は文字を消費しない遷移（ε遷移）のラベル。
const Epsilon rune = 0

// NFA は非決定性有限オートマトン。状態は 0..len(Next)-1 の番号で、初期状態は常に 0。
// 1つの文字に対して遷移先が複数あってよく、ε遷移も持てる。
type NFA struct {
	Alphabet []rune
	Next     []map[rune][]int // Next[状態][文字] = 遷移先の一覧
	Finals   map[int]bool
}

// DFA は決定性有限オートマトン。状態番号と初期状態の決まりは NFA と同じ。
// 遷移先は1文字につき高々1つ。遷移が無い文字を読んだら拒否する。
type DFA struct {
	Alphabet []rune
	Next     []map[rune]int // Next[状態][文字] = 遷移先
	Finals   map[int]bool
}

// String は有向グラフを課題の例と同じ書式で返す。
func (n NFA) String() string {
	var edges strings.Builder
	for from := range n.Next {
		for _, loop := range []bool{true, false} { // 課題の例に合わせ、自己ループを先に出す
			for _, c := range append([]rune{Epsilon}, n.Alphabet...) {
				for _, to := range n.Next[from][c] {
					if (to == from) == loop {
						writeEdge(&edges, stateName(from, len(n.Next), n.Finals), c, stateName(to, len(n.Next), n.Finals))
					}
				}
			}
		}
	}
	return header(n.Alphabet, len(n.Next), n.Finals) + edges.String()
}

// String は有向グラフを課題の例と同じ書式で返す。
func (d DFA) String() string {
	var edges strings.Builder
	for from := range d.Next {
		for _, loop := range []bool{true, false} { // 課題の例に合わせ、自己ループを先に出す
			for _, c := range d.Alphabet {
				if to, ok := d.Next[from][c]; ok && (to == from) == loop {
					writeEdge(&edges, stateName(from, len(d.Next), d.Finals), c, stateName(to, len(d.Next), d.Finals))
				}
			}
		}
	}
	return header(d.Alphabet, len(d.Next), d.Finals) + edges.String()
}

func header(alphabet []rune, count int, finals map[int]bool) string {
	var states, finalStates []string
	for s := 0; s < count; s++ {
		name := stateName(s, count, finals)
		states = append(states, name)
		if finals[s] {
			finalStates = append(finalStates, name)
		}
	}
	return fmt.Sprintf("alphabet: %q\nstates: %s\ninitial: q0\nfinals: %s\n",
		string(alphabet), strings.Join(states, ", "), strings.Join(finalStates, ", "))
}

// stateName は、最後の状態が唯一の受理状態なら qF、それ以外は q番号 と名付ける。
func stateName(state, count int, finals map[int]bool) string {
	if state > 0 && state == count-1 && len(finals) == 1 && finals[state] {
		return "qF"
	}
	return fmt.Sprintf("q%d", state)
}

func writeEdge(out *strings.Builder, from string, c rune, to string) {
	label := string(c)
	if c == Epsilon {
		label = "ε"
	} else if unicode.IsSpace(c) {
		label = fmt.Sprintf("%q", c) // 空白や改行も見えるようにする
	}
	fmt.Fprintf(out, "%s --%s--> %s\n", from, label, to)
}
