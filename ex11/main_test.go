package main

import (
	"strings"
	"testing"
)

func TestMyCsgAcceptor(t *testing.T) {
	for s, want := range map[string]bool{
		"aabbcc": true, "aabc": false, // 課題の例
		"": true, "abc": true, "aaabbbccc": true,
		"a": false, "b": false, "c": false, "ab": false, "bc": false,
		"abbc": false, "abcc": false, "acb": false, "cba": false, "abcabc": false, "aabcbc": false,
		"XYZ": false, "aXbYcZ": false, "abcd": false,
	} {
		if got := MyCsgAcceptor(s); got != want {
			t.Errorf("MyCsgAcceptor(%q) = %t, want %t", s, got, want)
		}
	}
}

// alphabet の長さ0〜maxLen の全文字列で、正解の文字列を直接作って比べた結果と一致するか。
func TestMyCsgAcceptorExhaustive(t *testing.T) {
	for alphabet, maxLen := range map[string]int{"abcXYZ": 6, "abc": 9} {
		words := []string{""}
		for n := 0; n <= maxLen; n++ {
			answer := strings.Repeat("a", n/3) + strings.Repeat("b", n/3) + strings.Repeat("c", n/3)
			var next []string
			for _, w := range words {
				if got, want := MyCsgAcceptor(w), w == answer; got != want {
					t.Errorf("MyCsgAcceptor(%q) = %t, want %t", w, got, want)
				}
				for _, c := range alphabet {
					next = append(next, w+string(c))
				}
			}
			words = next
		}
	}
}
