package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
)

// KleeneStar は sigma 上の長さ 0..m の全単語を辞書順（文字の順序は sigma での出現順）で返す。
// n = |sigma| として単語数は Σ n^k (k=0..m) で、n >= 2 なら Θ(n^m)。時間・空間ともこれに従う。
// （文字数まで数えると1語が最大 m 文字なので O(m * n^m)）
func KleeneStar(sigma string, m int) ([]string, error) {
	if m < 0 {
		return nil, errors.New("m must be >= 0")
	}
	return appendWords(nil, "", uniqueSymbols(sigma), m), nil
}

// appendWords は word と、word の後ろに最大 rest 文字を足した全単語を words に追加する。
// 自分を先に追加してから1文字ずつ伸ばす（行きがけ順）ので、そのまま辞書順になる。
// 作る文字列はすべて結果に入るため、余分に使うのは深さ m の再帰スタックだけ。
func appendWords(words []string, word string, symbols []rune, rest int) []string {
	words = append(words, word)
	if rest == 0 {
		return words
	}
	for _, c := range symbols {
		words = appendWords(words, word+string(c), symbols, rest-1)
	}
	return words
}

// uniqueSymbols は重複を除いた文字を出現順で返す。O(|sigma|)。
// アルファベットは集合なので、"aab" は "ab" と同じ。重複を残すと同じ単語が何度も出てしまう。
func uniqueSymbols(sigma string) []rune {
	seen := map[rune]bool{}
	var symbols []rune
	for _, c := range sigma {
		if !seen[c] {
			seen[c] = true
			symbols = append(symbols, c)
		}
	}
	return symbols
}

func main() {
	if len(os.Args) == 1 {
		for _, c := range []struct {
			sigma string
			m     int
		}{{"ab", 2}, {"aab", 2}, {"abc", 1}, {"ab", 0}, {"", 3}, {"ab", -1}} {
			words, err := KleeneStar(c.sigma, c.m)
			if err != nil {
				fmt.Printf("kleene_star(%q, %d) -> error: %v\n", c.sigma, c.m, err)
				continue
			}
			fmt.Printf("kleene_star(%q, %d) -> %q\n", c.sigma, c.m, words)
		}
		return
	}
	if len(os.Args) != 3 {
		usage()
	}
	m, err := strconv.Atoi(os.Args[2])
	if err != nil {
		usage()
	}
	words, err := KleeneStar(os.Args[1], m)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		usage()
	}
	fmt.Printf("%q\n", words)
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: ex02 [sigma m]  (m: integer >= 0)")
	os.Exit(1)
}
