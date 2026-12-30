package main

import (
	"fmt"
	"os"
)

// LevenshteinDistance は s1 を s2 に変えるのに必要な、挿入・削除・置換の最小回数を返す。
// 日本語の1文字を1回と数えるため、バイトではなく rune 単位で比べる。
// 表の各マスは左・上・左上だけで決まるので、直前の行と今の行の2行だけを持つ。
// 時間 O(|s1| * |s2|)、空間 O(|s2|)。
func LevenshteinDistance(s1, s2 string) int {
	r2 := []rune(s2)
	// prev[j] は「s1 の読み終えた部分」と「s2 の先頭 j 文字」の距離。
	prev := make([]int, len(r2)+1)
	curr := make([]int, len(r2)+1)
	// 空文字列から j 文字を作るには j 回の挿入が要る。
	for j := range prev {
		prev[j] = j
	}
	for _, c1 := range s1 {
		// s2 側が空なら、s1 の文字をすべて削除するしかない。
		curr[0] = prev[0] + 1
		for j, c2 := range r2 {
			best := prev[j] // 置換。同じ文字なら回数は増えない。
			if c1 != c2 {
				best++
			}
			if prev[j+1]+1 < best { // c1 を削除
				best = prev[j+1] + 1
			}
			if curr[j]+1 < best { // c2 を挿入
				best = curr[j] + 1
			}
			curr[j+1] = best
		}
		// 古い行は次の行の書き込み先として使い回す。
		prev, curr = curr, prev
	}
	return prev[len(r2)]
}

func main() {
	if len(os.Args) == 3 {
		fmt.Println(LevenshteinDistance(os.Args[1], os.Args[2]))
		return
	}
	if len(os.Args) != 1 {
		fmt.Fprintln(os.Stderr, "usage: ex03 [s1 s2]")
		os.Exit(1)
	}
	for _, c := range [][2]string{{"kitten", "sitting"}, {"flaw", "lawn"}, {"abc", "abc"}, {"", "abc"}, {"", ""}, {"こんにちは", "こんばんは"}} {
		fmt.Printf("levenshtein_distance(%q, %q) -> %d\n", c[0], c[1], LevenshteinDistance(c[0], c[1]))
	}
}
