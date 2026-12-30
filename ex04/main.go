package main

import (
	"fmt"
	"os"
)

// KleeneStarAcceptor は s が sigma の文字だけでできているか（s ∈ Σ*）を判定する。
// Σ* は長さ0の語も含むので、空文字列は sigma が空でも true になる。
// 集合を作るのに m 回、s を調べるのに n 回で、時間 O(n + m) = O(max(n, m))、空間 O(m)。
//
// これは map の検索が平均 O(1) という前提の計算量で、「reasonably sized alphabet」とは
// 表がメモリ（できれば CPU キャッシュ）に収まり、この前提が成り立つ大きさの Σ のこと。
// Σ が大きすぎると、表がメモリを圧迫し、キャッシュに載らず1回の検索も遅くなる。
// また、衝突が集中すると1回の検索は最悪 O(m) になり、s の判定だけで O(n * m) かかる。
func KleeneStarAcceptor(sigma, s string) bool {
	alphabet := make(map[rune]bool)
	for _, c := range sigma {
		alphabet[c] = true
	}
	for _, c := range s {
		if !alphabet[c] {
			return false
		}
	}
	return true
}

func main() {
	if len(os.Args) == 3 {
		fmt.Println(KleeneStarAcceptor(os.Args[1], os.Args[2]))
		return
	}
	if len(os.Args) != 1 {
		fmt.Fprintln(os.Stderr, "usage: ex04 [sigma s]")
		os.Exit(1)
	}
	for _, c := range [][2]string{{"hello world!", "hl"}, {"hello world!", "ec"}, {"ab", ""}, {"", ""}, {"", "a"}, {"あいう", "いいあ"}} {
		fmt.Printf("kleene_star_acceptor(%q, %q) -> %t\n", c[0], c[1], KleeneStarAcceptor(c[0], c[1]))
	}
}
