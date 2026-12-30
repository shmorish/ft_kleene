package automaton

import (
	"fmt"
	"strings"
)

const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789 \t\n\r\v\f"

// BuildNFA は正規表現から NFA を作る。
// 1つの項（文字と、続く演算子）ごとに状態を1つ足し、今の最後の状態 from から新しい状態 to へ繋ぐ。
//
//	x  : from --x--> to
//	x+ : from --x--> to, to --x--> to
//	x* : from --ε--> to, to --x--> to
//
// x* を ε で繋ぐのは遷移を1項あたり最大2本に抑えるため。
// ε を使わないと a*a*a* のような式で、飛ばせる項の先すべてへの遷移が要り O(n²) になる。
// 状態は最大 n+1、遷移は最大 2n なので、時間・空間とも O(n)。
func BuildNFA(regex string) (NFA, error) {
	nfa := NFA{Next: []map[rune][]int{{}}, Finals: map[int]bool{}}
	seen := map[rune]bool{}
	symbols := []rune(regex)

	for i := 0; i < len(symbols); {
		c := symbols[i]
		if c == '*' || c == '+' {
			return NFA{}, fmt.Errorf("position %d: operator %q has no character before it", i, c)
		}
		if !strings.ContainsRune(letters, c) {
			return NFA{}, fmt.Errorf("position %d: unsupported character %q", i, c)
		}
		i++

		// 演算子は1文字につき1つ。2つ目があれば、次の周で「前に文字が無い」エラーになる。
		label, loop := c, false
		if i < len(symbols) && (symbols[i] == '*' || symbols[i] == '+') {
			loop = true
			if symbols[i] == '*' {
				label = Epsilon
			}
			i++
		}

		if !seen[c] {
			seen[c] = true
			nfa.Alphabet = append(nfa.Alphabet, c)
		}
		from, to := len(nfa.Next)-1, len(nfa.Next)
		nfa.Next = append(nfa.Next, map[rune][]int{})
		nfa.Next[from][label] = append(nfa.Next[from][label], to)
		if loop {
			nfa.Next[to][c] = append(nfa.Next[to][c], to)
		}
	}

	nfa.Finals[len(nfa.Next)-1] = true
	return nfa, nil
}
