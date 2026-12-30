package main

import (
	"regexp"
	"testing"
)

func TestMyRgAcceptor(t *testing.T) {
	for _, c := range []struct {
		s    string
		want bool
	}{
		{"abbaaabab", true}, // 課題の例
		{"abaaaab", false},  // 課題の例
		{"", false},
		{"abaaaa", false},   // 先頭6文字だけ
		{"abaaaaab", true},  // 最短
		{"abbaaaab", true},  // 最短
		{"abcaaaab", false}, // 3文字目が範囲外
		{"abbaaaabb", false},
		{"abbaaaabab", true},  // q8 -> q7 -> q8
		{"abbaaaabbab", true}, // q8 -> q6 -> q7 -> q8
		{"abbaaaab\n", false},
		{"abbaaaabあ", false},
	} {
		if got := MyRgAcceptor(c.s); got != c.want {
			t.Errorf("MyRgAcceptor(%q) = %t, want %t", c.s, got, c.want)
		}
	}
}

// {a,b,c} 上の長さ0〜10の全文字列 w について、w と "abbaaa"+w を標準の regexp と比べる。
func TestMyRgAcceptorExhaustive(t *testing.T) {
	re := regexp.MustCompile(`^(?:ab(a|b)aaa(a|b)*ab)$`)
	var check func(w string)
	check = func(w string) {
		for _, s := range []string{w, "abbaaa" + w} {
			if got, want := MyRgAcceptor(s), re.MatchString(s); got != want {
				t.Fatalf("MyRgAcceptor(%q) = %t, want %t", s, got, want)
			}
		}
		if len(w) == 10 {
			return
		}
		for _, c := range []string{"a", "b", "c"} {
			check(w + c)
		}
	}
	check("")
}
