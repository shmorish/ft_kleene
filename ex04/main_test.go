package main

import "testing"

func TestKleeneStarAcceptor(t *testing.T) {
	for _, c := range []struct {
		sigma, s string
		want     bool
	}{
		{"hello world!", "hl", true},
		{"hello world!", "ec", false},
		{"ab", "", true},
		{"", "", true},
		{"", "a", false},
		{"ab", "abba", true},
		{"ab", "abbac", false},
		{"ab", "cab", false},
		{"ab", "A", false},
		{"あいう", "いいあ", true},
		{"あいう", "あえ", false},
		// 「あ」の UTF-8 の3バイトは「い」「や」のバイトだけで作れる。バイト単位で比べると誤って true になる。
		{"いや", "あ", false},
	} {
		if got := KleeneStarAcceptor(c.sigma, c.s); got != c.want {
			t.Errorf("KleeneStarAcceptor(%q, %q) = %t, want %t", c.sigma, c.s, got, c.want)
		}
	}
}
