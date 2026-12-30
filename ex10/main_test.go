package main

import "testing"

func TestPalindromeAcceptor(t *testing.T) {
	for s, want := range map[string]bool{
		"racecar": true, "42": false, // 課題の例
		"": true, "a": true, "aa": true, "ab": false, "abba": true, "abcba": true,
		"abca": false, "aab": false, "baa": false, "aaab": false, "dcbaabcd": true,
	} {
		if got := PalindromeAcceptor(s); got != want {
			t.Errorf("PalindromeAcceptor(%q) = %t, want %t", s, got, want)
		}
	}
}

func reverse(s string) string {
	r := ""
	for i := 0; i < len(s); i++ {
		r = s[i:i+1] + r
	}
	return r
}

// {a,b,c} の長さ0〜8の全文字列で、逆順にして比べた結果と一致するか。
func TestPalindromeAcceptorExhaustive(t *testing.T) {
	words := []string{""}
	for n := 0; n <= 8; n++ {
		var next []string
		for _, w := range words {
			if got, want := PalindromeAcceptor(w), w == reverse(w); got != want {
				t.Errorf("PalindromeAcceptor(%q) = %t, want %t", w, got, want)
			}
			next = append(next, w+"a", w+"b", w+"c")
		}
		words = next
	}
}
